# Mini E-Wallet & Ledger API

ระบบ REST API สำหรับกระเป๋าเงินอิเล็กทรอนิกส์ (Mini E-Wallet) และบัญชีแยกประเภท (Ledger) พัฒนาด้วยภาษา **Go** และ **Gin** เชื่อมต่อ **PostgreSQL** ผ่าน **GORM** พร้อมระบบยืนยันตัวตนด้วย **JWT** และ **bcrypt** ออกแบบตามหลัก **Layered Architecture** แยกหน้าที่ระหว่างชั้นรับ HTTP Request (`handler`), ชั้นกฎธุรกิจ (`service` พร้อม `WalletStore` และ `UserStore` Interface), ชั้นตรวจสอบสิทธิ์ (`middleware`), และชั้นจัดเก็บข้อมูล (`storage`) โดยเน้นความปลอดภัยของข้อมูลทางการเงินด้วย **ACID Transaction** และ **Row-Level Locking (`FOR UPDATE`)**

## เทคโนโลยีที่ใช้ (Tech Stack)

- **ภาษา:** Go
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **ORM & Database:** GORM (`gorm.io/gorm`) + PostgreSQL
- **Authentication & Security:** JWT (`github.com/golang-jwt/jwt/v5`) + bcrypt (`golang.org/x/crypto/bcrypt`)
- **Configuration & Environment:** `.env` (`godotenv`) + Docker (`docker-compose.yml`)

## โครงสร้างโปรเจกต์

```text
mini-eWallet/
├── main.go               # โหลด .env, เชื่อมต่อ PostgreSQL + AutoMigrate, ผูก Dependencies และรัน Gin (:8080)
├── handler/
│   ├── auth.go           # รับ Request สมัครสมาชิกและเข้าสู่ระบบ (/auth/register, /auth/login)
│   └── wallet.go         # รับ Request, Bind/Validate JSON และส่ง Response/Status Code
├── middleware/
│   └── jwt.go            # ตรวจสอบ Bearer JWT Token และคุ้มครอง Route ธุรกรรม
├── service/
│   ├── auth_service.go   # กำหนด UserStore Interface, Hash รหัสผ่านด้วย bcrypt และออก JWT Token
│   └── wallet_service.go # กำหนด WalletStore Interface, ตรวจสอบกฎทางธุรกิจ และดัก Error
├── storage/
│   ├── postgres.go       # จัดการ User, ACID Transaction, FOR UPDATE Lock, Ledger และกรองประวัติธุรกรรม
│   └── memory.go         # ตัวอย่าง In-Memory Store ทางเลือก
├── model/
│   ├── account.go        # โครงสร้างข้อมูล Account, Transaction (รวม Channel) และ Request DTOs
│   └── user.go           # โครงสร้างข้อมูล User และ Auth Request DTOs
├── docker-compose.yml    # คอนฟิกบริการ PostgreSQL (และเครื่องมือจัดการฐานข้อมูล)
├── .env.example          # ตัวอย่างตัวแปร Environment ที่ต้องตั้งค่า
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## สถาปัตยกรรมและฟีเจอร์หลัก (Architecture & Features)

- **การแยกชั้นการทำงาน (Layered Architecture & Interface):**
  - **Handler:** จัดการ HTTP binding, status code (`200`, `201`, `400`, `401`, `404`) และ JSON response สำหรับทั้ง Auth และ Wallet
  - **Middleware (`JWTAuth`):** ดึงและตรวจสอบ `Authorization: Bearer <token>` ยืนยันลายเซ็น HMAC (`HS256`) และวันหมดอายุ ก่อนส่ง request เข้าสู่ route ธุรกรรม
  - **Service:** แยกกฎธุรกิจผ่าน `WalletStore` และ `UserStore` Interface เพื่อลดการผูกมัดกับ implementation ของฐานข้อมูล
  - **Storage (`PostgresStore`):** ทำงานกับ PostgreSQL ผ่าน GORM ทั้งฝั่งผู้ใช้และธุรกรรมทางการเงินแบบ ACID
- **Authentication & Password Hashing:** สมัครสมาชิกและเข้าสู่ระบบผ่าน `/auth/register` และ `/auth/login` แฮชรหัสผ่านด้วย `bcrypt` และออก JWT Token ที่มี claims (`sub`, `email`, `exp`, `iat`)
- **ACID Transaction & Row-Level Locking (`FOR UPDATE`):** ใช้ `db.Transaction` ร่วมกับ `clause.Locking{Strength: "UPDATE"}` ในการฝาก ถอน และโอนเงิน เพื่อป้องกัน Race Condition เมื่อมีคำขอพร้อมกัน และทำ Rollback อัตโนมัติหากเกิดข้อผิดพลาดกลางคัน
- **การโอนเงินแบบลงบัญชีคู่และบันทึกช่องทาง (Dual-Entry Ledger & Channel Tracking):**
  - การโอนเงินบันทึกรายการคู่ (`TRANSFER_OUT` และ `TRANSFER_IN`) พร้อมอัปเดตยอดเงินทั้งสองบัญชีใน Transaction เดียว
  - การฝากและถอนบันทึกช่องทาง (`channel` เช่น `QR`, `ATM`) ลงในประวัติธุรกรรม และกรองประเภทธุรกรรมใน `GetTransactions` เพื่อไม่ให้แสดงรายการคู่โอนซ้ำซ้อน

## วิธีติดตั้งและรันโปรเจกต์

### สิ่งที่ต้องมีก่อนรัน

- Go เวอร์ชัน 1.21 ขึ้นไป
- Docker / Docker Compose หรือ PostgreSQL ที่รันพร้อมใช้งาน

### ขั้นตอนการรัน

1. โคลนโปรเจกต์และเข้าไปยังโฟลเดอร์:
   ```bash
   git clone https://github.com/Chaiyapat-Vich/mini-eWallet.git
   cd mini-eWallet
   ```

2. สร้างไฟล์ `.env` จาก `.env.example` แล้วตั้งค่าข้อมูลการเชื่อมต่อ PostgreSQL และ `JWT_SECRET` ให้เรียบร้อย (ห้าม commit ไฟล์ `.env` ขึ้น Git):
   ```bash
   cp .env.example .env
   ```

3. เปิดฐานข้อมูล PostgreSQL (เช่น ผ่าน `docker compose up -d`) แล้วดาวน์โหลด Dependencies:
   ```bash
   go mod tidy
   ```

4. เริ่มรันเซิร์ฟเวอร์ (ระบบจะรัน `AutoMigrate` เพื่อสร้างตาราง `users`, `accounts` และ `transactions` อัตโนมัติ):
   ```bash
   go run .
   ```
   เซิร์ฟเวอร์จะเริ่มทำงานที่ `http://localhost:8080`

## รายการ API Endpoints

| Method | Endpoint | Auth | คำอธิบาย |
| :--- | :--- | :---: | :--- |
| `POST` | `/auth/register` | Public | สมัครสมาชิกและแฮชรหัสผ่านด้วย `bcrypt` |
| `POST` | `/auth/login` | Public | ตรวจสอบข้อมูลผู้ใช้และคืน JWT Token |
| `POST` | `/accounts` | Bearer JWT | สร้างบัญชีใหม่ |
| `GET` | `/accounts/:id` | Bearer JWT | ดูข้อมูลบัญชีและยอดเงินคงเหลือ |
| `POST` | `/deposit` | Bearer JWT | ฝากเงินเข้าบัญชี (พร้อมระบุ `channel`) |
| `POST` | `/withdraw` | Bearer JWT | ถอนเงินออกจากบัญชี (พร้อมระบุ `channel`) |
| `POST` | `/transfers` | Bearer JWT | โอนเงินระหว่างบัญชี |
| `GET` | `/transactions/:id` | Bearer JWT | ดูประวัติธุรกรรม (Ledger) ของบัญชี |

## ตัวอย่างการใช้งาน (Request & Response)

### 1. สมัครสมาชิก (`POST /auth/register`)
**Request:**
```json
{
  "email": "test@example.com",
  "password": "password123"
}
```
**Response (`201 Created`):**
```json
{
  "id": "usr_1765391234567890000",
  "email": "test@example.com",
  "created_at": "2026-12-14T02:00:00+07:00"
}
```

### 2. เข้าสู่ระบบ (`POST /auth/login`)
**Request:**
```json
{
  "email": "test@example.com",
  "password": "password123"
}
```
**Response (`200 OK`):**
```json
{
  "token": "<jwt_token>"
}
```

### 3. สร้างบัญชี (`POST /accounts`) — ต้องแนบ `Authorization: Bearer <token>`
**Request:**
```json
{
  "owner_name": "Chaiyapat",
  "initial_balance": 1000
}
```
**Response (`201 Created`):**
```json
{
  "id": "acc_1765391234567890000",
  "owner_name": "Chaiyapat",
  "balance": 1000,
  "currency": "THB",
  "transaction": null
}
```

### 4. ฝากเงิน (`POST /deposit`) — ต้องแนบ `Authorization: Bearer <token>`
**Request:**
```json
{
  "acc_id": "acc_1765391234567890000",
  "amount": 250,
  "channel": "QR"
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Deposit Process",
  "account_balance": 1250
}
```

### 5. ถอนเงิน (`POST /withdraw`) — ต้องแนบ `Authorization: Bearer <token>`
**Request:**
```json
{
  "acc_id": "acc_1765391234567890000",
  "amount": 150,
  "channel": "ATM"
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Withdraw Process",
  "account_balance": 1100
}
```

### 6. โอนเงินระหว่างบัญชี (`POST /transfers`) — ต้องแนบ `Authorization: Bearer <token>`
**Request:**
```json
{
  "from_id": "acc_1765391234567890000",
  "to_id": "acc_1765391234567899999",
  "amount": 300
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Transfer Process",
  "account_balance": 800
}
```

### 7. ดูประวัติธุรกรรม (`GET /transactions/:id`) — ต้องแนบ `Authorization: Bearer <token>`
**Response (`200 OK`):**
```json
[
  {
    "transaction_id": "tx_1765391234567890000_out",
    "from_account_id": "acc_1765391234567890000",
    "to_account_id": "acc_1765391234567899999",
    "amount": 300,
    "type": "TRANSFER_OUT",
    "channel": "",
    "created_at": "2026-12-11T02:00:00+07:00"
  },
  {
    "transaction_id": "tx_1765391234567890000_wd",
    "from_account_id": "acc_1765391234567890000",
    "to_account_id": "acc_1765391234567890000",
    "amount": 150,
    "type": "WITHDRAW",
    "channel": "ATM",
    "created_at": "2026-12-11T01:55:00+07:00"
  }
]
```

### 8. ตัวอย่าง Error ที่ระบบรองรับ

- **ไม่แนบ Token หรือ Token ไม่ถูกต้อง/หมดอายุ (`401 Unauthorized`):**
  ```json
  {
    "error": "missing or invalid token"
  }
  ```
- **อีเมลหรือรหัสผ่านไม่ถูกต้อง (`401 Unauthorized`):**
  ```json
  {
    "error": "invalid email or password"
  }
  ```
- **ไม่พบบัญชี (`404 Not Found`):**
  ```json
  {
    "error": "account not found"
  }
  ```
- **โอนเข้าบัญชีตัวเอง (`400 Bad Request`):**
  ```json
  {
    "error": "accounts are same"
  }
  ```
- **ยอดเงินไม่พอสำหรับถอนหรือโอน (`400 Bad Request`):**
  ```json
  {
    "error": "your money Not enough"
  }
  ```

## แผนการพัฒนาต่อ (Roadmap)

- [x] แยกโครงสร้างโค้ดตาม Layered Architecture (`handler` / `service` / `storage` / `model` / `middleware`) และคั่น `WalletStore` / `UserStore` Interface
- [x] เชื่อมต่อ PostgreSQL ด้วย GORM, ใช้ ACID Transaction และ Row-Level Locking (`FOR UPDATE`) พร้อมบันทึก `channel` และกรองรายการคู่โอนใน Ledger
- [x] เพิ่มระบบสมัครสมาชิก/เข้าสู่ระบบด้วย `bcrypt` และ JWT พร้อม `JWTAuth` Middleware คุ้มครอง route ธุรกรรม
- [ ] เพิ่ม Idempotency Key เพื่อป้องกันการทำรายการซ้ำเมื่อเครือข่ายมีปัญหา
- [ ] เขียน Unit Test / Integration Test สำหรับ Service และ Storage