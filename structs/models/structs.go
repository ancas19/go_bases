package models

type Product struct {
	Id    uint64   `json: "id"`
	Name  string   `json: "name"`
	Type  Type     `json: "type"`
	Price float64  `json: "price"`
	Tags  []string `json: "tags"`
}

type Type struct {
	Id          uint64 `json: "id"`
	Code        string `json: "code"`
	Description string `json: "description"`
}

func (p Product) TotalPrice() float64 {
	return p.Price
}

func (p *Product) SetName(name string) {
	p.Name = name
}

func (p *Product) AddTags(tag ...string) {
	p.Tags = append(p.Tags, tag...)
}

type Car struct {
	Id       uint      `json: "id"`
	UserId   uint      `json: "userId"`
	Products []Product `json: "products"`
}

func (c *Car) AddProducts(p ...Product) {
	c.Products = append(c.Products, p...)
}

func (c Car) Total() float64 {
	var total float64
	for _, p := range c.Products {
		total += p.TotalPrice()
	}
	return total
}

func NewCar(userId uint) Car {
	return Car{UserId: userId}
}
