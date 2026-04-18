package main

import (
	"encoding/json"
	"fmt"
	"structuras/models"
)

func main() {
	var p1 models.Product
	p1.Id = 12
	p1.Name = "Tenis"
	p1.Price = 1200
	p1.Type = models.Type{}
	fmt.Println(p1)

	p2 := models.Product{
		Id:   1,
		Name: "Zapatos",
		Type: models.Type{
			Id:          12,
			Code:        "3433",
			Description: "dfdfd",
		},
		Price: 12220.33,
		Tags: []string{
			"heladera",
			"freezer",
		},
	}
	fmt.Println(p2)

	v, error := json.Marshal(p2)
	fmt.Println(error)
	fmt.Println(string(v))
	fmt.Println(p2.TotalPrice())
	fmt.Println(p2)
	p2.SetName("Aguacate")
	p2.AddTags("nuevo", "new", "Up")
	fmt.Println(p2)
}
