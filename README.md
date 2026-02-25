# How to run the project
1) สร้างโฟลเดอร์ go-api-gin-lab เข้าไปในโฟลเดอร์ที่เราสร้าง และสร้างไฟล์โค้ดที่ต้องการใช้
2) ทำการติดตั้ง Dependencies โดยใช้คำสั่ง go mod tidy
3) จากนั้น ทำการรัน Server โดยใช้คำสั่ง go run main.go
4) ถ้ารันได้ จะเห็นคำว่า Listening and serving HTTP on :8080
5) จากนั้นในอีก Terminal ก็จะสามารถทำการทดสอบ API ให้เลย

# Available API endpoints
1) GET /students
2) GET /students/:id
3) POST /students
   พร้อมตัวอย่าง Request JSON Body
{
  "id": "66090001",
  "name": "John Doe",
  "major": "Computer Science",
  "gpa": 3.8
}
5) PUT /students/:id
   ตัวอย่าง Request body
{
  "name": "Updated Name",
  "major": "IT",
  "gpa": 3.5
}
7) DELETE /students/:id
