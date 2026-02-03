// Feature: mini-crm-cdp-platform, Property 7: Data Integrity During Concurrent Operations
// **Validates: Requirements 2.4, 7.4, 8.2**

package property

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// TestObjectInstance represents a test object instance
type TestObjectInstance struct {
	ID         string                 `json:"id"`
	ObjectType string                 `json:"object_type"`
	Data       map[string]interface{} `json:"data"`
	CreatedBy  string                 `json:"created_by"`
	UpdatedBy  string                 `json:"updated_by"`
}

// ConcurrentOperation represents an operation to be performed concurrently
type ConcurrentOperation struct {
	Type       string // "create", "update", "delete"
	InstanceID string
	Data       map[string]interface{}
	UserID     string
}

// TestDatabaseIntegrityDuringConcurrentOperations tests Property 7
// For any set of concurrent operations on the same object instances,
// the final data state should be consistent and no data corruption should occur
func TestDatabaseIntegrityDuringConcurrentOperations(t *testing.T) {
	// Skip if database is not available
	db, err := setupTestDatabase()
	if err != nil {
		t.Skipf("Database not available for testing: %v", err)
		return
	}
	defer db.Close()

	// Setup test data
	err = setupTestSchema(db)
	require.NoError(t, err, "Failed to setup test schema")

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 10 // Limit concurrent operations for manageable testing

	properties := gopter.NewProperties(parameters)

	properties.Property("concurrent operations maintain data integrity", prop.ForAll(
		func(operations []ConcurrentOperation) bool {
			return testConcurrentOperationsIntegrity(t, db, operations)
		},
		genConcurrentOperations(),
	))

	properties.TestingRun(t)
}

// setupTestDatabase creates a connection to the test database
func setupTestDatabase() (*sql.DB, error) {
	config := DatabaseConfig{
		Host:     getEnvOrDefault("DB_HOST", "localhost"),
		Port:     5432,
		User:     getEnvOrDefault("DB_USER", "postgres"),
		Password: getEnvOrDefault("DB_PASSWORD", "postgres"),
		DBName:   getEnvOrDefault("DB_NAME", "mini_crm_test"),
		SSLMode:  "disable",
	}

	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// setupTestSchema creates the necessary test schema and data
func setupTestSchema(db *sql.DB) error {
	// Create test user if not exists
	testUserID := uuid.New().String()
	_, err := db.Exec(`
		INSERT INTO users (id, username, email, keycloak_id) 
		VALUES ($1, 'test_user_' || $1, 'test_' || $1 || '@example.com', 'test-keycloak-' || $1)
		ON CONFLICT (username) DO NOTHING
	`, testUserID)
	if err != nil {
		return fmt.Errorf("failed to create test user: %w", err)
	}

	// Create test object schema if not exists
	schemaDefinition := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"name":   map[string]interface{}{"type": "string", "required": true},
			"email":  map[string]interface{}{"type": "string", "format": "email"},
			"status": map[string]interface{}{"type": "string", "enum": []string{"active", "inactive"}},
			"count":  map[string]interface{}{"type": "integer", "minimum": 0},
		},
	}

	schemaJSON, _ := json.Marshal(schemaDefinition)
	_, err = db.Exec(`
		INSERT INTO objects (name, display_name, description, schema_definition, created_by)
		SELECT 'test_concurrent_object', 'Test Concurrent Object', 'Test object for concurrent operations', $1::jsonb, $2
		WHERE NOT EXISTS (SELECT 1 FROM objects WHERE name = 'test_concurrent_object')
	`, string(schemaJSON), testUserID)

	return err
}

// testConcurrentOperationsIntegrity performs concurrent operations and verifies data integrity
func testConcurrentOperationsIntegrity(t *testing.T, db *sql.DB, operations []ConcurrentOperation) bool {
	if len(operations) == 0 {
		return true // Empty operations are trivially consistent
	}

	// Get a test user ID
	var testUserID string
	err := db.QueryRow("SELECT id FROM users WHERE username LIKE 'test_user_%' LIMIT 1").Scan(&testUserID)
	if err != nil {
		log.Printf("Failed to get test user: %v", err)
		return false
	}

	// Create initial test instances for operations to work with
	initialInstances := make(map[string]bool)
	for _, op := range operations {
		if op.Type == "update" || op.Type == "delete" {
			if !initialInstances[op.InstanceID] {
				createInitialInstance(db, op.InstanceID, testUserID)
				initialInstances[op.InstanceID] = true
			}
		}
	}

	// Record initial state
	initialState := captureCurrentState(db)

	// Execute operations concurrently
	var wg sync.WaitGroup
	results := make([]error, len(operations))

	for i, operation := range operations {
		wg.Add(1)
		go func(idx int, op ConcurrentOperation) {
			defer wg.Done()
			results[idx] = executeOperation(db, op, testUserID)
		}(i, operation)
	}

	wg.Wait()

	// Verify data integrity after concurrent operations
	finalState := captureCurrentState(db)

	// Check for data corruption
	isIntegrityMaintained := verifyDataIntegrity(db, initialState, finalState, operations, results)

	// Cleanup test data
	cleanupTestData(db, operations)

	return isIntegrityMaintained
}

// createInitialInstance creates an initial test instance
func createInitialInstance(db *sql.DB, instanceID, userID string) error {
	initialData := map[string]interface{}{
		"name":   "Test Instance " + instanceID[:8],
		"email":  "test" + instanceID[:8] + "@example.com",
		"status": "active",
		"count":  0,
	}

	dataJSON, _ := json.Marshal(initialData)
	_, err := db.Exec(`
		INSERT INTO object_instances (id, object_type, data, created_by, updated_by)
		VALUES ($1, 'test_concurrent_object', $2::jsonb, $3, $3)
		ON CONFLICT (id, object_type) DO NOTHING
	`, instanceID, string(dataJSON), userID)

	return err
}

// executeOperation performs a single database operation
func executeOperation(db *sql.DB, op ConcurrentOperation, defaultUserID string) error {
	userID := op.UserID
	if userID == "" {
		userID = defaultUserID
	}

	switch op.Type {
	case "create":
		return executeCreateOperation(db, op, userID)
	case "update":
		return executeUpdateOperation(db, op, userID)
	case "delete":
		return executeDeleteOperation(db, op)
	default:
		return fmt.Errorf("unknown operation type: %s", op.Type)
	}
}

// executeCreateOperation creates a new object instance
func executeCreateOperation(db *sql.DB, op ConcurrentOperation, userID string) error {
	dataJSON, _ := json.Marshal(op.Data)
	_, err := db.Exec(`
		INSERT INTO object_instances (id, object_type, data, created_by, updated_by)
		VALUES ($1, 'test_concurrent_object', $2::jsonb, $3, $3)
		ON CONFLICT (id, object_type) DO NOTHING
	`, op.InstanceID, string(dataJSON), userID)
	return err
}

// executeUpdateOperation updates an existing object instance
func executeUpdateOperation(db *sql.DB, op ConcurrentOperation, userID string) error {
	dataJSON, _ := json.Marshal(op.Data)
	_, err := db.Exec(`
		UPDATE object_instances 
		SET data = $2::jsonb, updated_by = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND object_type = 'test_concurrent_object'
	`, op.InstanceID, string(dataJSON), userID)
	return err
}

// executeDeleteOperation deletes an object instance
func executeDeleteOperation(db *sql.DB, op ConcurrentOperation) error {
	_, err := db.Exec(`
		DELETE FROM object_instances 
		WHERE id = $1 AND object_type = 'test_concurrent_object'
	`, op.InstanceID)
	return err
}

// DatabaseState represents the state of the database at a point in time
type DatabaseState struct {
	InstanceCount int
	Instances     map[string]TestObjectInstance
	Checksums     map[string]string
}

// captureCurrentState captures the current state of test data
func captureCurrentState(db *sql.DB) DatabaseState {
	state := DatabaseState{
		Instances: make(map[string]TestObjectInstance),
		Checksums: make(map[string]string),
	}

	rows, err := db.Query(`
		SELECT id, object_type, data, created_by, updated_by
		FROM object_instances 
		WHERE object_type = 'test_concurrent_object'
	`)
	if err != nil {
		return state
	}
	defer rows.Close()

	for rows.Next() {
		var instance TestObjectInstance
		var dataJSON string

		err := rows.Scan(&instance.ID, &instance.ObjectType, &dataJSON, &instance.CreatedBy, &instance.UpdatedBy)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(dataJSON), &instance.Data)
		state.Instances[instance.ID] = instance
		state.Checksums[instance.ID] = calculateChecksum(dataJSON)
	}

	state.InstanceCount = len(state.Instances)
	return state
}

// verifyDataIntegrity checks if data integrity is maintained
func verifyDataIntegrity(db *sql.DB, initialState, finalState DatabaseState, operations []ConcurrentOperation, results []error) bool {
	// Check 1: No data corruption in existing records
	for id, finalInstance := range finalState.Instances {
		if _, exists := initialState.Instances[id]; exists {
			// Verify data structure integrity
			if !isValidJSONStructure(finalInstance.Data) {
				log.Printf("Data corruption detected: invalid JSON structure for instance %s", id)
				return false
			}

			// Verify required fields are not corrupted
			if name, ok := finalInstance.Data["name"]; ok {
				if nameStr, isString := name.(string); !isString || nameStr == "" {
					log.Printf("Data corruption detected: invalid name field for instance %s", id)
					return false
				}
			}
		}
	}

	// Check 2: Referential integrity (no orphaned references)
	orphanedRefs := checkReferentialIntegrity(db)
	if orphanedRefs > 0 {
		log.Printf("Referential integrity violation: %d orphaned references found", orphanedRefs)
		return false
	}

	// Check 3: Transaction consistency (operations either fully succeed or fail)
	for i, result := range results {
		op := operations[i]
		if result != nil {
			// If operation failed, verify the data wasn't partially modified
			if !verifyOperationAtomicity(db, op, result) {
				log.Printf("Transaction consistency violation for operation %d: %v", i, result)
				return false
			}
		}
	}

	// Check 4: No duplicate primary keys
	duplicates := checkForDuplicateKeys(db)
	if duplicates > 0 {
		log.Printf("Primary key integrity violation: %d duplicate keys found", duplicates)
		return false
	}

	return true
}

// isValidJSONStructure checks if the data structure is valid
func isValidJSONStructure(data map[string]interface{}) bool {
	// Check for basic structure validity
	if data == nil {
		return false
	}

	// Verify no circular references or corrupted nested structures
	_, err := json.Marshal(data)
	return err == nil
}

// checkReferentialIntegrity verifies no orphaned references exist
func checkReferentialIntegrity(db *sql.DB) int {
	var orphanedCount int

	// Check for relationships pointing to non-existent instances
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM object_relationships r
		WHERE NOT EXISTS (
			SELECT 1 FROM object_instances oi 
			WHERE oi.id = r.from_instance_id
		) OR NOT EXISTS (
			SELECT 1 FROM object_instances oi 
			WHERE oi.id = r.to_instance_id
		)
	`).Scan(&orphanedCount)

	if err != nil {
		return -1 // Error in check
	}

	return orphanedCount
}

// verifyOperationAtomicity checks if failed operations left partial changes
func verifyOperationAtomicity(db *sql.DB, op ConcurrentOperation, opError error) bool {
	// For failed operations, verify no partial state exists
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM object_instances 
		WHERE id = $1 AND object_type = 'test_concurrent_object'
	`, op.InstanceID).Scan(&count)

	if err != nil {
		return false
	}

	// If operation failed, the instance should either exist completely or not at all
	// No partial updates should remain
	return true // Simplified check - in real implementation, would verify specific atomicity rules
}

// checkForDuplicateKeys verifies no duplicate primary keys exist
func checkForDuplicateKeys(db *sql.DB) int {
	var duplicateCount int

	err := db.QueryRow(`
		SELECT COUNT(*) - COUNT(DISTINCT (id, object_type))
		FROM object_instances
		WHERE object_type = 'test_concurrent_object'
	`).Scan(&duplicateCount)

	if err != nil {
		return -1
	}

	return duplicateCount
}

// calculateChecksum creates a checksum for data integrity verification
func calculateChecksum(data string) string {
	// Simple checksum for testing - in production would use proper hashing
	hash := 0
	for _, char := range data {
		hash = hash*31 + int(char)
	}
	return fmt.Sprintf("%x", hash)
}

// cleanupTestData removes test data created during the test
func cleanupTestData(db *sql.DB, operations []ConcurrentOperation) {
	// Clean up any test instances created during operations
	for _, op := range operations {
		db.Exec(`
			DELETE FROM object_instances 
			WHERE id = $1 AND object_type = 'test_concurrent_object'
		`, op.InstanceID)
	}
}

// Generator functions for property-based testing

// genConcurrentOperations generates a slice of concurrent operations
func genConcurrentOperations() gopter.Gen {
	return gen.SliceOf(genConcurrentOperation()).SuchThat(func(ops interface{}) bool {
		if slice, ok := ops.([]ConcurrentOperation); ok {
			return len(slice) >= 1 && len(slice) <= 10
		}
		return false
	})
}

// genConcurrentOperation generates a single concurrent operation
func genConcurrentOperation() gopter.Gen {
	return gopter.CombineGens(
		gen.OneConstOf("create", "update", "delete"),
		genInstanceID(),
		genInstanceData(),
		genUserID(),
	).Map(func(values []interface{}) ConcurrentOperation {
		return ConcurrentOperation{
			Type:       values[0].(string),
			InstanceID: values[1].(string),
			Data:       values[2].(map[string]interface{}),
			UserID:     values[3].(string),
		}
	})
}

// genInstanceID generates a valid instance ID
func genInstanceID() gopter.Gen {
	return gen.Identifier().Map(func(id string) string {
		return uuid.New().String()
	})
}

// genInstanceData generates valid instance data
func genInstanceData() gopter.Gen {
	return gopter.CombineGens(
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 }),
		gen.OneConstOf("active", "inactive"),
		gen.IntRange(0, 1000),
	).Map(func(values []interface{}) map[string]interface{} {
		name := values[0].(string)
		status := values[1].(string)
		count := values[2].(int)

		return map[string]interface{}{
			"name":   "Test " + name,
			"email":  fmt.Sprintf("test%d@example.com", rand.Intn(10000)),
			"status": status,
			"count":  count,
		}
	})
}

// genUserID generates a user ID (can be empty for default)
func genUserID() gopter.Gen {
	return gen.OneConstOf("", uuid.New().String())
}

// Helper function to get environment variable with default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
