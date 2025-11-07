# 🔐 RBAC System - Role-Based Access Control

ระบบจัดการสิทธิ์การเข้าถึงตามบทบาท (Role-Based Access Control) เขียนด้วย Golang

## 📋 คุณสมบัติ

- ✅ ระบบล็อกอิน/ล็อกเอาท์
- ✅ 3 ระดับบทบาท: Admin, Manager, User
- ✅ ควบคุมการเข้าถึงหน้าเว็บตามบทบาท
- ✅ UI สวยงาม responsive design
- ✅ Session management
- ✅ Middleware สำหรับตรวจสอบสิทธิ์

## 🎭 บทบาทและสิทธิ์

### 👑 Admin
- เข้าถึงได้ทุกหน้า (Admin, Manager, User)
- จัดการผู้ใช้ทั้งหมด
- ตั้งค่าระบบ

### 👔 Manager
- เข้าถึงหน้า Manager และ User
- จัดการข้อมูล อนุมัติคำขอ
- ดูรายงาน

### 👤 User
- เข้าถึงหน้า User เท่านั้น
- ดูข้อมูลส่วนตัว
- แก้ไขโปรไฟล์

## 🚀 วิธีใช้งาน

### ติดตั้งและรัน

```bash
# 1. เข้าไปยัง directory
cd RBAC

# 2. รันโปรแกรม
go run main.go
```

### เข้าใช้งาน

เปิดเว็บเบราว์เซอร์แล้วไปที่:
```
http://localhost:8080
```

### ข้อมูลล็อกอิน

| บทบาท | Username | Password |
|--------|----------|----------|
| Admin | admin | admin123 |
| Manager | manager | manager123 |
| User | user | user123 |

## 📁 โครงสร้างโปรเจค

```
RBAC/
├── main.go              # โค้ดหลักของระบบ
├── templates/           # HTML templates
│   ├── home.html       # หน้าแรก
│   ├── login.html      # หน้าล็อกอิน
│   ├── dashboard.html  # หน้า Dashboard
│   ├── admin.html      # หน้า Admin
│   ├── manager.html    # หน้า Manager
│   └── user.html       # หน้า User
├── go.mod              # Go module file
└── README.md           # คู่มือการใช้งาน
```

## 🔧 โครงสร้างโค้ด

### ส่วนสำคัญใน main.go

1. **Struct และ Constants**
   - `Role`: ประเภทบทบาท
   - `User`: ข้อมูลผู้ใช้
   - `Session`: ข้อมูล session

2. **Middleware**
   - `requireRole()`: ตรวจสอบสิทธิ์ตามบทบาท

3. **Handlers**
   - `loginHandler()`: จัดการการล็อกอิน
   - `dashboardHandler()`: แสดงหน้า dashboard
   - `adminHandler()`: หน้า admin only
   - `managerHandler()`: หน้า manager/admin
   - `userHandler()`: หน้าทุกคน

## 🧪 ทดสอบ RBAC

### ทดสอบ Admin
1. ล็อกอินด้วย admin/admin123
2. สามารถเข้าหน้า `/admin`, `/manager`, `/user` ได้ทั้งหมด

### ทดสอบ Manager
1. ล็อกอินด้วย manager/manager123
2. สามารถเข้าหน้า `/manager`, `/user` ได้
3. เข้าหน้า `/admin` จะได้รับข้อความ 403 Forbidden

### ทดสอบ User
1. ล็อกอินด้วย user/user123
2. สามารถเข้าหน้า `/user` ได้เท่านั้น
3. เข้าหน้า `/admin` หรือ `/manager` จะได้รับข้อความ 403 Forbidden

## 🔒 Security Features

- Session-based authentication
- Role-based middleware protection
- HTTP-only cookies
- Password comparison (ในการใช้งานจริงควรใช้ bcrypt)

## 📝 หมายเหตุ

⚠️ **สำหรับการพัฒนาเท่านั้น**

โค้ดนี้เป็นตัวอย่างเพื่อการเรียนรู้ ไม่ควรนำไปใช้ใน production โดยตรง

สิ่งที่ควรปรับปรุงสำหรับ production:
- ใช้ database จริง (ไม่ใช่ in-memory map)
- เข้ารหัสรหัสผ่านด้วย bcrypt
- ใช้ HTTPS
- ใช้ secure session store (เช่น Redis)
- เพิ่ม CSRF protection
- เพิ่ม rate limiting
- เพิ่ม logging

## 📚 เรียนรู้เพิ่มเติม

RBAC เป็นแนวทางในการจัดการสิทธิ์ที่นิยมใช้กันมาก เหมาะสำหรับ:
- ระบบที่มีผู้ใช้หลายประเภท
- ต้องการควบคุมการเข้าถึงข้อมูล
- แยกหน้าที่ความรับผิดชอบ (Separation of Concerns)

## 🤝 Contributing

สามารถ fork และพัฒนาต่อได้เลยครับ!

## 📄 License

MIT License - ใช้งานได้ฟรี

---

Made with ❤️ in Golang
