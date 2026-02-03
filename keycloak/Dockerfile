FROM quay.io/keycloak/keycloak:23.0

# Copy realm configuration for import
COPY realm-config.json /opt/keycloak/data/import/realm-config.json

# Copy custom theme
COPY themes/crm-theme /opt/keycloak/themes/crm-theme

# Set environment variables for database connection
ENV KC_DB=postgres
ENV KC_HEALTH_ENABLED=true
ENV KC_METRICS_ENABLED=true
ENV KC_HOSTNAME_STRICT=false
ENV KC_HOSTNAME_STRICT_HTTPS=false
ENV KC_HTTP_ENABLED=true

# Create keycloak database in PostgreSQL
USER root
RUN microdnf install -y postgresql && microdnf clean all

USER 1000

# Build Keycloak with PostgreSQL support
RUN /opt/keycloak/bin/kc.sh build --db=postgres

# Set the entrypoint to start Keycloak with realm import
ENTRYPOINT ["/opt/keycloak/bin/kc.sh"]
CMD ["start", "--import-realm", "--optimized"]