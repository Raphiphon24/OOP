package main

import "fmt"

// Interface สำหรับสัตว์
type Animal interface {
	Eat(food string)
	Walk()
	MakeSound()
}

// Struct สำหรับเสือ
type Tiger struct {
	Name   string
	Weight float64 // กิโลกรัม
	Height float64 // เซนติเมตร
	Age    int     // ปี
}

// Methods ของ Tiger
func (t Tiger) Eat(food string) {
	fmt.Println(t.Name, "กำลังกิน", food)
}

func (t Tiger) Walk() {
	fmt.Println(t.Name, "กำลังเดินอย่างสง่างาม")
}

func (t Tiger) MakeSound() {
	fmt.Println(t.Name, "คำราม: Roar!")
}

// Struct สำหรับยีราฟ
type Giraffe struct {
	Name   string
	Weight float64 // กิโลกรัม
	Height float64 // เซนติเมตร
	Age    int     // ปี
}

// Methods ของ Giraffe
func (g Giraffe) Eat(food string) {
	fmt.Println(g.Name, "กำลังกินใบไม้จากต้นสูง")
}

func (g Giraffe) Walk() {
	fmt.Println(g.Name, "กำลังเดินอย่างสง่างามบนทุ่งหญ้า")
}

func (g Giraffe) MakeSound() {
	fmt.Println(g.Name, "ส่งเสียง: Hum!")
}

// main function
func main() {
	// สร้างเสือและยีราฟ
	tiger := Tiger{Name: "เสือโคร่ง", Weight: 220.5, Height: 120, Age: 5}
	giraffe := Giraffe{Name: "ยีราฟลายจุด", Weight: 800.0, Height: 500, Age: 7}

	// เรียกใช้ Methods ของเสือ
	tiger.Eat("เนื้อวัว")
	tiger.Walk()
	tiger.MakeSound()

	fmt.Println("-----")

	// เรียกใช้ Methods ของยีราฟ
	giraffe.Eat("ใบไม้")
	giraffe.Walk()
	giraffe.MakeSound()
}
