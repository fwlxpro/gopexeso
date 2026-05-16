package main 

import (
	"fmt"
  "log"	
	"os"
	"encoding/json"
)
 
type Pair struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Pair string `json:"pair"`
}

type Cards struct {
	Pairs []Pair `json:"pairs"`
}

func main(){
    cards, err := loadCards()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(cards)


 }
func loadCards()(Cards, error){
	file ,err := os.Open("json-example/setanimals.json")

if err != nil {
	return Cards{}, err 
	}

decoder := json.NewDecoder(file)
var cards Cards
err = decoder.Decode(&cards)

if err != nil {
	return Cards{}, err
}

return cards, nil 
}
