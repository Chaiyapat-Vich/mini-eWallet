# Mini E-Wallet & Ledger API

ระบบ REST API สำหรับกระเป๋าเงินอิเล็กทรอนิกส์ (Mini E-Wallet) และบัญชีแยกประเภท (Ledger) พัฒนาด้วยภาษา **Go** และ **Gin** เชื่อมต่อ **PostgreSQL** ผ่าน **GORM** ออกแบบตามหลัก **Layered Architecture** แยกหน้าที่ระหว่างชั้นรับ HTTP Request (`handler`), ชั้นกฎธุรกิจ (`service` พร้อม `WalletStore` Interface), และชั้นจัดเก็บข้อมูล (`storage`) โดยเน้นความปลอดภัยของข้อมูลทางการเงินด้วย **ACID Transaction** และ **Row-Level Locking (`FOR UPDATE`)**

## เทคโนโลยีที่ใช้ (Tech Stack)

- **ภาษา:** Go
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **ORM & Database:** GORM (`gorm.io/gorm`) + PostgreSQL
- **Configuration & Environment:** `.env` (`godotenv`) + Docker (`docker-compose.yml`)

## โครงสร้างโปรเจกต์

```text
mini-eWallet/
├── main.go               # โหลด .env, เชื่อมต่อ PostgreSQL + AutoMigrate, ผูก Dependencies และรัน Gin (:8080)
├── handler/
│   └── wallet.go         # รับ Request, Bind/Validate JSON และส่ง Response/Status Code
├── service/
│   └── wallet_service.go # กำหนด WalletStore Interface, ตรวจสอบกฎทางธุรกิจ และดัก Error
├── storage/
│   ├── postgres.go       # จัดการ ACID Transaction, FOR UPDATE Lock, Ledger และกรองประวัติธุรกรรม
│   └── memory.go         # ตัวอย่าง In-Memory Store ทางเลือก
├── model/
│   └── account.go        # โครงสร้างข้อมูล Account, Transaction (รวม Channel) และ Request DTOs
├── docker-compose.yml    # คอนฟิกบริการ PostgreSQL (และเครื่องมือจัดการฐานข้อมูล)
├── .env.example          # ตัวอย่างตัวแปร Environment ที่ต้องตั้งค่า
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## สถาปัตยกรรมและฟีเจอร์หลัก (Architecture & Features)

- **การแยกชั้นการทำงาน (Layered Architecture & Interface):**
  - **Handler:** จัดการ HTTP binding, status code (`200`, `201`, `400`, `404`) และ JSON response
  - **Service:** ตรวจสอบกฎการเงิน (เช่น ห้ามโอนเข้าบัญชีตัวเอง, ตรวจสอบยอดเงินและจำนวนเงิน) และสื่อสารผ่าน `WalletStore` Interface เพื่อลดการผูกมัดกับ implementation ของฐานข้อมูล
  - **Storage (`PostgresStore`):** ทำงานกับ PostgreSQL ผ่าน GORM พร้อมล็อกแถวข้อมูลและจัดการ Transaction แบบ ACID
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

2. สร้างไฟล์ `.env` จาก `.env.example` แล้วตั้งค่าข้อมูลการเชื่อมต่อ PostgreSQL ให้เรียบร้อย (ห้าม commit ไฟล์ `.env` ขึ้น Git):
   ```bash
   cp .env.example .env
   ```

3. เปิดฐานข้อมูล PostgreSQL (เช่น ผ่าน `docker compose up -d`) แล้วดาวน์โหลด Dependencies:
   ```bash
   go mod tidy
   ```

4. เริ่มรันเซิร์ฟเวอร์ (ระบบจะรัน `AutoMigrate` เพื่อสร้างตาราง `accounts` และ `transactions` อัตโนมัติ):
   ```bash
   go run .
   ```
   เซิร์ฟเวอร์จะเริ่มทำงานที่ `http://localhost:8080`

## รายการ API Endpoints

| Method | Endpoint | คำอธิบาย |
| :--- | :--- | :--- |
| `POST` | `/accounts` | สร้างบัญชีใหม่ |
| `GET` | `/accounts/:id` | ดูข้อมูลบัญชีและยอดเงินคงเหลือ |
| `POST` | `/deposit` | ฝากเงินเข้าบัญชี (พร้อมระบุ `channel`) |
| `POST` | `/withdraw` | ถอนเงินออกจากบัญชี (พร้อมระบุ `channel`) |
| `POST` | `/transfers` | โอนเงินระหว่างบัญชี |
| `GET` | `/transactions/:id` | ดูประวัติธุรกรรม (Ledger) ของบัญชี |

## ตัวอย่างการใช้งาน (Request & Response)

### 1. สร้างบัญชี (`POST /accounts`)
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

### 2. ฝากเงิน (`POST /deposit`)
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

### 3. ถอนเงิน (`POST /withdraw`)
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

### 4. โอนเงินระหว่างบัญชี (`POST /transfers`)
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

### 5. ดูประวัติธุรกรรม (`GET /transactions/:id`)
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

### 6. ตัวอย่าง Error ที่ระบบรองรับ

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

- [x] แยกโครงสร้างโค้ดตาม Layered Architecture (`handler` / `service` / `storage` / `model`) และคั่น `WalletStore` Interface
- [x] เชื่อมต่อ PostgreSQL ด้วย GORM, ใช้ ACID Transaction และ Row-Level Locking (`FOR UPDATE`) พร้อมบันทึก `channel` และกรองรายการคู่โอนใน Ledger
- [ ] เขียน Unit Test / Integration Test สำหรับ Service และ Storage
- [ ] เพิ่ม Idempotency Key เพื่อป้องกันการทำรายการซ้ำเมื่อเครือข่ายมีปัญหา
- [ ] เพิ่มระบบยืนยันตัวตนและกำหนดสิทธิ์ผู้ใช้ด้วย JWT