# Mini E-Wallet & Ledger API

ระบบ REST API สำหรับกระเป๋าเงินอิเล็กทรอนิกส์ (Mini E-Wallet) และบัญชีแยกประเภท (Ledger) พัฒนาด้วยภาษา **Go** และ **Gin** Framework โปรเจกต์นี้จำลองการทำงานหลักของระบบการเงินฝั่ง Backend แบบ Layered Architecture แยกหน้าที่ระหว่างชั้นรับ HTTP Request (`handler`), ชั้นกฎธุรกิจ (`service`), และชั้นจัดเก็บข้อมูล (`storage`) โดยจัดเก็บข้อมูลในหน่วยความจำแบบปลอดภัยต่อการทำงานพร้อมกัน (Thread-Safe In-Memory Storage)

## เทคโนโลยีที่ใช้ (Tech Stack)

- **ภาษา:** Go
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **การเก็บข้อมูล:** Thread-Safe In-Memory Store (`sync.Mutex`)

## โครงสร้างโปรเจกต์

```text
mini-eWallet/
├── main.go               # เชื่อมต่อ Dependencies และตั้งค่า Routes บนพอร์ต :8080
├── handler/
│   └── wallet.go         # รับ Request, Bind/Validate JSON และส่ง Response/Status Code
├── service/
│   └── wallet_service.go # ตรวจสอบกฎทางธุรกิจ (Business Rules) และดัก Error ก่อนเข้า Storage
├── storage/
│   └── memory.go         # จัดการข้อมูลในหน่วยความจำ, สร้าง Ledger และล็อก Concurrency ด้วย Mutex
├── model/                # โครงสร้างข้อมูล (Account, Transaction) และ Request DTOs
├── go.mod
├── go.sum
└── README.md
```

## สถาปัตยกรรมและฟีเจอร์หลัก (Architecture & Features)

- **การแยกชั้นการทำงาน (Layered Architecture):**
  - **Handler:** จัดการ HTTP binding, status code (`200`, `201`, `400`, `404`) และรูปแบบ JSON response โดยไม่ปนตรรกะการเงิน
  - **Service:** รวมกฎการเงินทั้งหมด เช่น ห้ามโอนเข้าบัญชีตัวเอง, ตรวจสอบยอดเงินคงเหลือเพียงพอ, ตรวจสอบบัญชีต้นทาง/ปลายทาง และป้องกัน nil pointer
  - **Storage:** โฟกัสเฉพาะการอ่าน-เขียนข้อมูลใน map, สร้างรายการธุรกรรม และรักษาความปลอดภัยของข้อมูลร่วมกันด้วย `sync.Mutex`
- **การจัดการบัญชี (Account Management):** สร้างบัญชีใหม่พร้อมยอดเงินเริ่มต้น (`THB`) และเรียกดูข้อมูลบัญชีพร้อมยอดคงเหลือ
- **การฝากและถอนเงิน (Deposit & Withdrawal):** รองรับการทำรายการผ่านช่องทางที่ระบุ (เช่น `ATM`, `BANK_TRANSFER`) พร้อมตรวจสอบจำนวนเงินและยอดเงินคงเหลือ
- **การโอนเงินแบบลงบัญชีคู่ (Dual-Entry Peer-to-Peer Transfers):** ทุกการโอนเงินจะบันทึกรายการเดินบัญชีแยกประเภท (Ledger) ทั้งฝั่งผู้โอน (`TRANSFER_OUT`) และฝั่งผู้รับ (`TRANSFER_IN`) พร้อมเวลาทำรายการ (`CreatedAt`) เพื่อตรวจสอบเส้นทางการเงินย้อนหลังได้
- **ความปลอดภัยเมื่อทำงานพร้อมกัน (Concurrency Safety):** ใช้ `sync.Mutex` (`Lock` / `defer Unlock`) ใน `MemoryStore` เพื่อป้องกันปัญหา Race Condition เมื่อมี Request เข้ามาพร้อมกัน

## วิธีติดตั้งและรันโปรเจกต์

### สิ่งที่ต้องมีก่อนรัน

- ติดตั้ง Go เวอร์ชัน 1.21 ขึ้นไป

### ขั้นตอนการรัน

1. โคลนโปรเจกต์ลงเครื่อง:
   ```bash
   git clone https://github.com/Chaiyapat-Vich/mini-eWallet.git
   cd mini-eWallet
   ```

2. ดาวน์โหลดและจัดระเบียบ Dependencies:
   ```bash
   go mod tidy
   ```

3. เริ่มรันเซิร์ฟเวอร์:
   ```bash
   go run .
   ```
   เซิร์ฟเวอร์จะเริ่มทำงานที่ `http://localhost:8080`

## รายการ API Endpoints

| Method | Endpoint | คำอธิบาย |
| :--- | :--- | :--- |
| `POST` | `/accounts` | สร้างบัญชีใหม่ |
| `GET` | `/accounts/:id` | ดูข้อมูลบัญชีและยอดเงินคงเหลือ |
| `POST` | `/deposit` | ฝากเงินเข้าบัญชี |
| `POST` | `/withdraw` | ถอนเงินออกจากบัญชี |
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
  "id": "acc_1",
  "owner_name": "Chaiyapat",
  "balance": 1000,
  "currency": "THB",
  "transaction": []
}
```

### 2. ฝากเงิน (`POST /deposit`)
**Request:**
```json
{
  "acc_id": "acc_1",
  "amount": 500,
  "channel": "ATM"
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Deposit Process",
  "account_balance": 1500
}
```

### 3. ถอนเงิน (`POST /withdraw`)
**Request:**
```json
{
  "acc_id": "acc_1",
  "amount": 200,
  "channel": "ATM"
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Withdraw Process",
  "account_balance": 1300
}
```

### 4. โอนเงินระหว่างบัญชี (`POST /transfers`)
**Request:**
```json
{
  "from_id": "acc_1",
  "to_id": "acc_2",
  "amount": 300
}
```
**Response (`200 OK`):**
```json
{
  "message": "Completed Transfer Process",
  "account_balance": 1000
}
```

### 5. ดูประวัติธุรกรรม (`GET /transactions/:id`)
**Response (`200 OK`):**
```json
[
  {
    "transaction_id": "tx_1_in",
    "from_account_id": "ATM",
    "to_account_id": "acc_1",
    "amount": 500,
    "type": "Deposit via ATM",
    "created_at": "2026-12-10T19:30:00+07:00"
  },
  {
    "transaction_id": "tx_3_out",
    "from_account_id": "acc_1",
    "to_account_id": "acc_2",
    "amount": 300,
    "type": "TRANSFER_OUT",
    "created_at": "2026-12-10T19:35:00+07:00"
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

- [x] แยกโครงสร้างโค้ดให้ชัดเจนตามสถาปัตยกรรม (`handler` / `service` / `storage`) และทดสอบเคส Error
- [ ] คั่น `interface` ระหว่าง `service` กับ `storage` เพื่อรองรับการสลับ Implementation และ Unit Test
- [ ] ย้ายการเก็บข้อมูลไปยังฐานข้อมูล PostgreSQL ด้วย GORM และใช้ Database Transaction (ACID)
- [ ] เพิ่มระบบ Idempotency Key เพื่อป้องกันการส่งคำสั่งโอนเงินซ้ำ
- [ ] เพิ่มระบบยืนยันตัวตนและกำหนดสิทธิ์ผู้ใช้ด้วย JWT