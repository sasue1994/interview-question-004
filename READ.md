# interview-question-004

มี 2 ส่วน

| | |
| --- | --- |
| Backend | http://localhost:8080 |
| Frontend |  http://localhost:4200 |

---

## 1. Backend (Go with Gin)

### การ start app

```bash
cd backend
go mod tidy          # ดาวน์โหลด go lib
go run ./cmd/api     # start app
```

### API: Save Customer

| | |
| --- | --- |
| **Method** | `POST` |
| **Path** | `/api/v1/customer` |
| **URL** | http://localhost:8080/api/v1/customer |

**Request body**

```json
{
  "fname": "first name",
  "lname": "last name",
  "email": "email@example.com",
  "phoneNo": "0123456789",
  "profileBase64": "SGVsbG8=",
  "birthdate": "2000-01-01",
  "OccuptionId": "1",
  "genderId": "1"
}
```

### Database ใช้ SQLite 

**Table: `customers`**

| Column | Type | หมายเหตุ |
| --- | --- | --- |
| `id` | INTEGER | PRIMARY KEY AUTOINCREMENT |
| `first_name` | TEXT | NOT NULL |
| `last_name` | TEXT | NOT NULL |
| `phone_no` | TEXT | |
| `email` | TEXT | UNIQUE |
| `profile_base64` | TEXT | |
| `birth_date` | TEXT | |
| `occupation_id` | TEXT | |
| `gender_id` | TEXT | |
| `createDate` | TEXT | DEFAULT CURRENT_TIMESTAMP |
| `createBy` | TEXT | |
| `updateDate` | TEXT | |
| `updateBy` | TEXT | |

---

## 2. Frontend (Angular)

### การ start app

```bash
cd fontend
npm install
ng serve
```

### หน้าเว็บ


มี 1 หน้า http://localhost:4200/home 
