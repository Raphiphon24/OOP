# Class เสือ
class Tiger:
    def __init__(self, name, weight, height, age):
        self.name = name
        self.weight = weight  # น้ำหนัก (kg)
        self.height = height  # ส่วนสูง (cm)
        self.age = age        # อายุ (ปี)

    # พฤติกรรม
    def eat(self, food):
        print(f"{self.name} กำลังกิน {food}")

    def walk(self):
        print(f"{self.name} เดินอย่างสง่างาม")

    def roar(self):
        print(f"{self.name} คำรามดังมาก!")

# Class ยีราฟ
class Giraffe:
    def __init__(self, name, weight, height, age):
        self.name = name
        self.weight = weight  # น้ำหนัก (kg)
        self.height = height  # ส่วนสูง (cm)
        self.age = age        # อายุ (ปี)

    # พฤติกรรม
    def eat(self, food):
        print(f"{self.name} กำลังกิน {food} จากยอดไม้")

    def walk(self):
        print(f"{self.name} ก้าวยาวอย่างช้าๆ")

    def make_sound(self):
        print(f"{self.name} ส่งเสียงเบาๆ")
