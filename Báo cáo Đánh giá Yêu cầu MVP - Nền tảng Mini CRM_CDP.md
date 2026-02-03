

## 3. Các Khuyến nghị Chi tiết để Hoàn thiện

Dưới đây là các khuyến nghị cụ thể để cải thiện tài liệu, được trình bày dưới dạng các vấn đề và đề xuất giải pháp.



### Khuyến nghị 2: Tăng độ Cụ thể cho các Acceptance Criteria (AC)

| Vấn đề | Phân tích | Giải pháp đề xuất |
| :--- | :--- | :--- |
| **AC còn chung chung, có thể gây hiểu lầm** | Một số AC sử dụng các thuật ngữ chủ quan ("intuitive") hoặc chưa định nghĩa rõ các kịch bản xử lý, có thể dẫn đến việc đội ngũ phát triển phải tự diễn giải, gây rủi ro về phạm vi và chất lượng. | **Làm rõ các AC sau:**<br>- **Req 1, AC 4:** Thay vì "preserve existing data", hãy định nghĩa rõ các kịch bản: Khi xóa một trường, dữ liệu cũ sẽ được ẩn đi hay xóa vĩnh viễn? Khi đổi kiểu dữ liệu, hệ thống có tự động chuyển đổi (cast) dữ liệu không?<br>- **Req 3, AC 3:** Thay vì "handle cascade operations", hãy liệt kê các tùy chọn cấu hình mà Admin có thể chọn: `Ngăn chặn Xóa (Restrict)`, `Xóa theo (Cascade)`, `Gán giá trị Null (Set Null)`.<br>- **Req 4, AC 3:** Làm rõ mức độ "granular". Trong MVP, chúng ta cần bảo mật đến cấp trường (field-level) hay chỉ cần cấp đối tượng (object-level) là đủ?<br>- **Req 3, AC 4:** Thay "intuitive interfaces" bằng mô tả cụ thể hơn, ví dụ: "Hệ thống cung cấp một cửa sổ tìm kiếm (lookup) để người dùng chọn và liên kết các bản ghi." |

### Khuyến nghị 3: Nâng cao Trải nghiệm Người dùng cuối (End-User Experience)

| Vấn đề | Phân tích | Giải pháp đề xuất |
| :--- | :--- | :--- |
| **Spec đang hơi thiên về góc nhìn kỹ thuật và quản trị** | Tài liệu hiện tại tập trung nhiều vào vai trò Admin và các hoạt động nền tảng. Tuy nhiên, người dùng cuối (nhân viên nghiệp vụ) mới là đối tượng sử dụng sản phẩm hàng ngày. Trải nghiệm của họ cần được đặt lên hàng đầu. | **Bổ sung các User Story và AC từ góc nhìn của End-User:**<br>- **Thêm User Story cho `Requirement 6`:** "Là một nhân viên nghiệp vụ, tôi muốn xem dữ liệu được sắp xếp một cách logic và gọn gàng, để tôi có thể nhanh chóng tìm thấy thông tin mình cần."<br>- **Thêm AC cho `Requirement 2`:** "Hệ thống cung cấp giao diện dạng bảng để xem danh sách các bản ghi, cho phép người dùng tùy chỉnh các cột hiển thị và sắp xếp dữ liệu." và "Giao diện tìm kiếm cho phép người dùng lọc dữ liệu theo nhiều điều kiện kết hợp (AND/OR)." |