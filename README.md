# Mini E-Wallet & Ledger API

ระบบ REST API สำหรับกระเป๋าเงินอิเล็กทรอนิกส์ (Mini E-Wallet) และบัญชีแยกประเภท (Ledger) พัฒนาด้วยภาษา **Go** และ **Gin** Framework โปรเจกต์นี้จำลองการทำงานหลักของระบบการเงินฝั่ง Backend ได้แก่ การจัดการบัญชี การฝากเงิน การถอนเงิน การโอนเงินระหว่างบัญชี และการบันทึกประวัติธุรกรรม โดยจัดเก็บข้อมูลในหน่วยความจำแบบปลอดภัยต่อการทำงานพร้อมกัน (Thread-Safe In-Memory Storage)

## เทคโนโลยีที่ใช้ (Tech Stack)

- **ภาษา:** Go
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **การเก็บข้อมูล:** Thread-Safe In-Memory Store (`sync.Mutex`)

## โครงสร้างโปรเจกต์

```text
mini-eWallet/
├── main.go               # ตั้งค่า Router และจัดการ HTTP Route Handlers
├── model/                # โครงสร้างข้อมูล (Data Models) และ DTOs สำหรับรับ Request
├── storage/              # ระบบจัดเก็บข้อมูลในหน่วยความจำและตรรกะการบันทึกบัญชี
│   └── memory.go
├── go.mod
├── go.sum
└── README.md
```

## ฟีเจอร์หลักและแนวคิดการออกแบบ (Features & Design)

- **การจัดการบัญชี (Account Management):** สร้างบัญชีใหม่พร้อมยอดเงินเริ่มต้น (`THB`) และเรียกดูข้อมูลบัญชีพร้อมยอดคงเหลือ
- **การฝากและถอนเงิน (Deposit & Withdrawal):** รองรับการทำรายการผ่านช่องทางที่ระบุ (เช่น `ATM`, `BANK_TRANSFER`) พร้อมตรวจสอบยอดเงินคงเหลือและจำนวนเงินก่อนอัปเดตยอด
- **การโอนเงินแบบลงบัญชีคู่ (Dual-Entry Peer-to-Peer Transfers):** ทุกการโอนเงินจะบันทึกรายการเดินบัญชีแยกประเภท (Ledger) ทั้งฝั่งผู้โอน (`TRANSFER_OUT`) และฝั่งผู้รับ (`TRANSFER_IN`) พร้อมเวลาทำรายการ เพื่อให้สามารถตรวจสอบเส้นทางการเงินย้อนหลังได้
- **ความปลอดภัยเมื่อทำงานพร้อมกัน (Concurrency Safety):** ใช้ `sync.Mutex` ครอบการทำงานตั้งแต่ขั้นตอนตรวจสอบยอด อัปเดตยอด ไปจนถึงการคืนค่ายอดเงินล่าสุด เพื่อป้องกันปัญหา Race Condition เมื่อมี Request เข้ามาพร้อมกัน
- **การตรวจสอบเงื่อนไขธุรกรรม (Transaction Validation):**
  - ปฏิเสธรายการที่จำนวนเงินน้อยกว่าหรือเท่ากับ `0`
  - ป้องกันการโอนเงินเข้าบัญชีเดิมของตัวเอง
  - ตรวจสอบยอดเงินคงเหลือก่อนตัดยอดทั้งในขั้นตอนการถอนและการโอน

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
| `GET` | `/transfers/:id` | ดูประวัติธุรกรรม (Ledger) ของบัญชี |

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
  "message": "Completed withdraw Process",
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
**ตัวอย่าง Error เมื่อยอดเงินไม่พอ (`400 Bad Request`):**
```json
{
  "error": "your money Not enough"
}
```

### 5. ดูประวัติธุรกรรม (`GET /transfers/:id`)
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

## แผนการพัฒนาต่อ (Roadmap)

- [ ] แยกโครงสร้างโค้ดให้ชัดเจนตามสถาปัตยกรรม (`handler` / `service` / `repository`)
- [ ] ย้ายการเก็บข้อมูลไปยังฐานข้อมูล PostgreSQL ด้วย GORM และใช้ Database Transaction (ACID)
- [ ] เพิ่มระบบ Idempotency Key เพื่อป้องกันการส่งคำสั่งโอนเงินซ้ำ
- [ ] เพิ่มระบบยืนยันตัวตนและกำหนดสิทธิ์ผู้ใช้ด้วย JWT