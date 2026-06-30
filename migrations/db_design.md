# Database Schema Design - RIZZ TCG DB

Tài liệu này mô tả chi tiết thiết kế cơ sở dữ liệu của dự án **DanteShop (RIZZ TCG)** được lưu trữ trên Google Sheets và đồng bộ qua PostgreSQL. Dưới đây là sơ đồ quan hệ (ERD) và đặc tả chi tiết của từng bảng để bạn dễ dàng theo dõi và chỉnh sửa.

---

## 1. Sơ đồ Quan hệ Thực thể (ERD)

Dưới đây là sơ đồ quan hệ giữa các bảng được vẽ bằng cú pháp **Mermaid.js**. Bạn có thể xem trực tiếp trên các trình duyệt Markdown hoặc các công cụ vẽ sơ đồ hỗ trợ Mermaid.

```mermaid
erDiagram
    addresses ||--o{ users : "1-n (address_id)"
    categories ||--o{ products : "1-n (category_id)"
    categories ||--o{ discounts : "1-n (category_id)"
    products ||--o{ discounts : "1-n (product_id)"
    roles ||--o{ users : "1-n (role_id)"
    users ||--o{ orders : "1-n (user_id)"
    warehouses ||--o{ warehouse_stocks : "1-n (warehouse_id)"
    products ||--o{ warehouse_stocks : "1-n (product_id)"

    addresses {
        varchar(50) id PK
        varchar(255) name "Tên Tỉnh/Huyện/Xã"
        varchar(50) parent_id FK "ID địa chỉ cha"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    categories {
        varchar(50) id PK
        varchar(255) name "Tên danh mục"
        varchar(50) parent_id FK "ID danh mục cha"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    products {
        varchar(50) id PK
        varchar(255) name "Tên thẻ bài/sản phẩm"
        text image "Link ảnh sản phẩm"
        bigint quantity "Số lượng tồn kho"
        numeric price "Giá tiền"
        varchar(100) pos_id "Mã định danh hệ thống POS"
        varchar(50) category_id FK "Danh mục sản phẩm"
        varchar(100) shopee_id "Mã sản phẩm trên Shopee"
        varchar(50) type "Loại sản phẩm (product/...)"
        text note "Ghi chú sản phẩm"
        varchar(50) language "Ngôn ngữ thẻ bài"
        varchar(100) code "Mã thẻ bài (ví dụ: RA02-EN000)"
        varchar(100) foil "Hiệu ứng lấp lánh / foil"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    roles {
        varchar(50) id PK
        varchar(100) name "Tên vai trò"
        text permissions "Danh sách quyền hạn"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    users {
        varchar(50) id PK "Firebase UID"
        varchar(255) email "Email đăng nhập"
        varchar(255) name "Tên người dùng"
        varchar(50) phone "Số điện thoại"
        varchar(50) address_id FK "ID địa chỉ giao hàng"
        varchar(50) role_id FK "ID vai trò"
        varchar(255) street "Địa chỉ chi tiết (số nhà, tên đường)"
        timestamp created_at "Ngày đăng ký"
        timestamp updated_at "Ngày cập nhật"
    }

    discounts {
        varchar(50) id PK "Mã Code giảm giá"
        varchar(255) name "Tên chương trình giảm giá"
        varchar(50) category_id FK "Áp dụng cho danh mục"
        varchar(50) product_id FK "Áp dụng cho sản phẩm cụ thể"
        numeric min "Giá trị đơn hàng tối thiểu"
        bigint limit "Giới hạn số lượt dùng"
        numeric value "Giá trị giảm giá (số tiền hoặc %)"
        varchar(20) status "Trạng thái (active/inactive)"
        bigint count "Số lượt đã sử dụng"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    orders {
        varchar(50) id PK "Mã đơn hàng"
        timestamp time "Thời gian đặt hàng"
        varchar(50) user_id FK "Khách hàng mua"
        text product_id "Chuỗi ID sản phẩm (legacy)"
        numeric total "Tổng tiền thanh toán"
        varchar(50) status "Trạng thái (pending/paid/cancelled/failed)"
        varchar(100) tracking_code "Mã vận đơn"
        varchar(100) shipping_method "Phương thức ship (cod/bank_transfer)"
        text shipping_address "Địa chỉ nhận hàng đầy đủ"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    transactions {
        varchar(50) id PK "Mã giao dịch SePay"
        timestamp time "Thời gian giao dịch"
        varchar(100) account "Tài khoản nhận tiền"
        numeric value "Số tiền giao dịch"
        numeric balance "Số dư tài khoản"
        text description "Nội dung chuyển khoản"
        timestamp created_at "Ngày lưu log"
    }

    warehouses {
        varchar(50) id PK
        varchar(255) name "Tên kho hàng"
        varchar(255) address "Địa chỉ kho"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }

    warehouse_stocks {
        varchar(50) warehouse_id PK, FK
        varchar(50) product_id PK, FK
        bigint quantity "Số lượng tồn tại kho"
        timestamp created_at "Ngày tạo"
        timestamp updated_at "Ngày cập nhật"
    }
```

---

## 2. Chi tiết Cấu trúc các Bảng

> [!NOTE]
> Tất cả các trường kiểu thời gian (`created_at`, `updated_at`) đều dùng kiểu dữ liệu `timestamp with time zone` (PostgreSQL) và tự động cập nhật mặc định là `CURRENT_TIMESTAMP`.

### 2.1. Bảng `addresses` (Địa chỉ hành chính)
Lưu thông tin phân cấp hành chính của Việt Nam phục vụ việc chọn khu vực giao hàng.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID hành chính (Ví dụ: `805` cho An Giang) |
| **name** | `varchar(255)` | `Name string` | | `NOT NULL` | Tên Tỉnh, Quận/Huyện, hoặc Xã/Phường |
| **parent_id** | `varchar(50)` | `ParentID *string` | **FK** | Liên kết `addresses(id)` | ID của địa điểm cấp cha (ví dụ: ID của Huyện hoặc Tỉnh) |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo bản ghi |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật bản ghi |

---

### 2.2. Bảng `categories` (Danh mục sản phẩm)
Phân loại thẻ bài theo trò chơi (Yugioh, Pokemon, One Piece...).

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID danh mục |
| **name** | `varchar(255)` | `Name string` | | `NOT NULL` | Tên danh mục (ví dụ: `Pokemon`) |
| **parent_id** | `varchar(50)` | `ParentID *string` | **FK** | Liên kết `categories(id)` | ID danh mục cha (nếu có) |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo bản ghi |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật bản ghi |

---

### 2.3. Bảng `products` (Sản phẩm / Thẻ bài)
Danh sách thẻ bài bán lẻ hoặc nguyên bộ bài (deck).

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID sản phẩm |
| **name** | `varchar(255)` | `Name string` | | `NOT NULL` | Tên đầy đủ của thẻ bài / hộp sản phẩm |
| **image** | `text` | `Image string` | | | URL hình ảnh |
| **quantity** | `bigint` | `Quantity int` | | `DEFAULT 0` | Số lượng tồn kho |
| **price** | `numeric(12,2)` | `Price float64` | | `DEFAULT 0.00` | Giá bán lẻ VND |
| **pos_id** | `varchar(100)` | `PosID string` | | | ID sản phẩm trên hệ thống POS Pancake |
| **category_id** | `varchar(50)` | `CategoryID *string` | **FK** | Liên kết `categories(id)` | Nhóm danh mục |
| **shopee_id** | `varchar(100)` | `ShopeeID string` | | | ID sản phẩm trên sàn Shopee |
| **type** | `varchar(50)` | `Type string` | | | Loại sản phẩm (ví dụ: `product`) |
| **note** | `text` | `Note string` | | | Ghi chú chi tiết, tình trạng thẻ bài (mint, near-mint) |
| **language** | `varchar(50)` | `Language string` | | | Ngôn ngữ (EN, JP, VN) |
| **code** | `varchar(100)` | `Code string` | | | Mã thẻ bài (ví dụ: `RA02-EN000`) |
| **foil** | `varchar(100)` | `Foil string` | | | Hiệu ứng lấp lánh / foil / độ hiếm |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo sản phẩm |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật sản phẩm gần nhất |

---

### 2.4. Bảng `roles` (Vai trò & Quyền hạn)
Quản lý vai trò (admin, customer...) và quyền hạn tương ứng của người dùng.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID vai trò |
| **name** | `varchar(100)` | `Name string` | | `UNIQUE`, `NOT NULL` | Tên vai trò (ví dụ: `admin`, `customer`) |
| **permissions** | `text` | `Permissions string` | | | Danh sách quyền hạn (chuỗi JSON hoặc phân tách bằng dấu phẩy) |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo vai trò |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật vai trò gần nhất |

---

### 2.5. Bảng `users` (Người dùng)
Thông tin tài khoản khách hàng đăng nhập qua Firebase (Google Sign-In) và quyền hạn của họ.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | Firebase User UID |
| **email** | `varchar(255)` | `Email string` | | `UNIQUE`, `NOT NULL` | Email liên hệ đăng nhập |
| **name** | `varchar(255)` | `Name string` | | | Tên hiển thị người dùng |
| **phone** | `varchar(50)` | `Phone string` | | | Số điện thoại liên lạc |
| **address_id** | `varchar(50)` | `AddressID *string` | **FK** | Liên kết `addresses(id)` | ID khu vực Tỉnh/Huyện/Xã của khách |
| **role_id** | `varchar(50)` | `RoleID *string` | **FK** | Liên kết `roles(id)` | ID vai trò của người dùng |
| **street** | `varchar(255)` | `Street string` | | | Số nhà, ngõ ngách, tên đường chi tiết |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm khách đăng ký / lưu profile |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật thông tin gần nhất |

---

### 2.6. Bảng `discounts` (Mã giảm giá)
Quản lý các chương trình ưu đãi, mã Coupon mua hàng.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | Mã Code giảm giá (Ví dụ: `KM10`) |
| **name** | `varchar(255)` | `Name string` | | | Tên chương trình ưu đãi |
| **category_id** | `varchar(50)` | `CategoryID *string` | **FK** | Liên kết `categories(id)` | Chỉ áp dụng cho danh mục này (nếu có) |
| **product_id** | `varchar(50)` | `ProductID *string` | **FK** | Liên kết `products(id)` | Chỉ áp dụng cho sản phẩm này (nếu có) |
| **min** | `numeric(12,2)` | `Min float64` | | `DEFAULT 0.00` | Giá trị đơn hàng tối thiểu để áp dụng |
| **limit** | `bigint` | `Limit int` | | `DEFAULT 0` | Giới hạn tối đa số lượt mã này được dùng |
| **value** | `numeric(12,2)` | `Value float64` | | `DEFAULT 0.00` | Số tiền được giảm (hoặc tỷ lệ %) |
| **status** | `varchar(20)` | `Status DiscountStatus`| | `DEFAULT 'active'` | Trạng thái mã (`active` hoặc `inactive`) |
| **count** | `bigint` | `Count int` | | `DEFAULT 0` | Số lượt khách hàng thực tế đã dùng |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo mã giảm giá |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật cấu hình mã gần nhất |

---

### 2.7. Bảng `orders` (Đơn hàng)
Lưu trữ thông tin đặt hàng tổng quan.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | Mã đơn hàng (Ví dụ: `260618231956858725`) |
| **time** | `timestamp with tz` | `Time time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm đặt mua hàng |
| **user_id** | `varchar(50)` | `UserID *string` | **FK** | Liên kết `users(id)` | ID người đặt mua hàng |
| **product_id** | `text` | `ProductID string` | | | Chuỗi ID các sản phẩm cách nhau bởi dấu phẩy (legacy) |
| **total** | `numeric(12,2)` | `Total float64` | | `DEFAULT 0.00` | Tổng giá trị đơn hàng sau khi giảm giá |
| **status** | `varchar(50)` | `Status OrderStatus` | | `DEFAULT 'pending'` | Trạng thái (`pending`, `paid`, `cancelled`, `failed`) |
| **tracking_code**| `varchar(100)` | `TrackingCode string` | | | Mã vận đơn giao hàng từ hãng vận chuyển |
| **shipping_method**| `varchar(100)`| `ShippingMethod ShippingMethod`| | | Phương thức thanh toán (`cod`, `bank_transfer`) |
| **shipping_address**| `text` | `ShippingAddress string`| | | Địa chỉ nhận hàng hoàn chỉnh |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm ghi nhận đơn hàng |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật đơn hàng gần nhất |

---

### 2.8. Bảng `transactions` (Giao dịch chuyển khoản ngân hàng)
Lịch sử dòng tiền được thông báo tự động từ SePay.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID giao dịch SePay gửi về (đảm bảo không trùng lặp) |
| **time** | `timestamp with tz` | `Time time.Time` | | | Thời điểm giao dịch ngân hàng xảy ra |
| **account** | `varchar(100)` | `Account string` | | | Số tài khoản nhận tiền |
| **value** | `numeric(12,2)` | `Value float64` | | | Số tiền giao dịch (VND) |
| **balance** | `numeric(12,2)` | `Balance float64` | | | Số dư tài khoản sau giao dịch |
| **description** | `text` | `Description string` | | | Nội dung giao dịch chuyển tiền (dùng so khớp đơn hàng) |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm hệ thống lưu log giao dịch |

---

### 2.9. Bảng `warehouses` (Kho hàng)
Quản lý các kho chứa hàng.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **id** | `varchar(50)` | `ID string` | **PK** | `NOT NULL` | ID kho hàng |
| **name** | `varchar(255)` | `Name string` | | `NOT NULL` | Tên kho hàng |
| **address** | `varchar(255)` | `Address string` | | | Địa chỉ kho |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm tạo kho |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật thông tin kho |

---

### 2.10. Bảng `warehouse_stocks` (Tồn kho tại từng kho)
Theo dõi số lượng tồn kho chi tiết của từng sản phẩm tại các kho hàng khác nhau.

| Tên Cột | Kiểu Dữ Liệu (PostgreSQL) | Mapping Go (GORM) | Khóa | Ràng buộc / Mặc định | Mô tả |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **warehouse_id**| `varchar(50)`| `WarehouseID string` | **PK, FK**| Liên kết `warehouses(id)` | ID kho hàng |
| **product_id** | `varchar(50)` | `ProductID string` | **PK, FK**| Liên kết `products(id)` | ID sản phẩm |
| **quantity** | `bigint` | `Quantity int` | | `DEFAULT 0` | Số lượng tồn kho của sản phẩm tại kho này |
| **created_at** | `timestamp with tz` | `CreatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm khởi tạo lượng tồn tại kho này |
| **updated_at** | `timestamp with tz` | `UpdatedAt time.Time` | | `DEFAULT CURRENT_TIMESTAMP` | Thời điểm cập nhật số lượng gần nhất |

---

## 3. Hướng dẫn Chỉnh sửa & Phát triển tiếp

> [!TIP]
> **Cách mở rộng thêm bảng hoặc cột mới:**
> 1. Thêm cột tương ứng trong tệp cấu hình model Go tại thư mục `danteshop-be/component/models/<file>.go`.
> 2. Đảm bảo khai báo đúng thẻ `gorm:"..."` và tag `json:"..."` tương thích với kiểu CamelCase ở Frontend.
> 3. Cập nhật file SQL Migration [danteshop_uat.sql](file:///e:/Work/DanteShop/danteshop-be/migrations/danteshop_uat.sql) để khi setup cơ sở dữ liệu ở môi trường mới sẽ có đầy đủ các ràng buộc cần thiết.
> 4. Cập nhật các DTO tại `danteshop-fe/src/data/dto/` và Mapper tương ứng để đảm bảo luồng đồng bộ dữ liệu hoạt động trơn tru.

---

## 4. Hướng dẫn Khởi tạo & Đồng bộ Dữ liệu (Docker)

### 4.1. Khởi tạo Database và Dữ liệu có sẵn
Khi clone dự án lần đầu, việc khởi chạy `docker-compose up` sẽ tự động tạo và nạp dữ liệu UAT có sẵn (danh mục, sản phẩm, và địa chỉ hành chính Việt Nam):
- Cấu hình volume trong `docker-compose.yml` đã được thiết lập mount file [danteshop_uat.sql](file:///e:/Work/DanteShop/danteshop-be/migrations/danteshop_uat.sql) vào thư mục khởi tạo `/docker-entrypoint-initdb.d/` của container Postgres.
- Cơ chế khởi động của Postgres container sẽ tự động import file này nếu thư mục lưu trữ volume `pgdata` còn trống.

### 4.2. Đồng bộ dữ liệu thay đổi ngược lại các file SQL
Khi thay đổi dữ liệu/cấu trúc bảng trực tiếp trên database và muốn lưu lại các thay đổi đó vào các file SQL để commit lên Git:
- Chạy file script [dump_db.bat](file:///e:/Work/DanteShop/danteshop-be/dump_db.bat) tại thư mục gốc backend:
  ```bash
  .\dump_db.bat
  ```
- Script sẽ tự động xuất ra hai file:
  - [danteshop_uat.sql](file:///e:/Work/DanteShop/danteshop-be/migrations/danteshop_uat.sql) (Chứa toàn bộ cấu trúc bảng và dữ liệu hiện tại).
  - [danteshop.sql](file:///e:/Work/DanteShop/danteshop-be/migrations/danteshop.sql) (Chứa cấu trúc bảng trống, phục vụ khởi tạo môi trường production).

