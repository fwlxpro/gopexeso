package main 

import (
	"fmt"
  "log"	
	"os"
	"encoding/json"
  "math/rand"
)
 
type Pair struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Pair string `json:"pair"`
}

type Cards struct {
	Pairs []Pair `json:"pairs"`
}


type Card struct {
	Row int 
	Col int
	Content string
	PairID int
	Flipped bool
}

func addtoMemory(memory []Card, card Card ) []Card{
memory = append(memory, card )
if len(memory) > 5 {
	memory = memory[1:]
}
return memory
}

func checkPair(card1 Card, card2 Card,PlayerTurn bool, pcScore int, playerScore int )(int, int ){

if card1.PairID == card2.PairID{
	if PlayerTurn {
	fmt.Println("Gratulace našel jsi pár!")
  playerScore++
	} else {
		fmt.Println("Počítač našel pár!")
		pcScore++
	}
} else {
	fmt.Println("Bohužel, Karty se neshodují.")
}
return pcScore,playerScore
}




func allFlipped(grid [][]Card) bool {
	for r := range grid {
		for c :=  range grid[r] {
			if !grid[r][c].Flipped {
				return false
			}
		}
	}
	return true
}

func main(){
    cards, err := loadCards()
    if err != nil {
        log.Fatal(err)
    }
    
    
		fmt.Println("Kolik sloupců chceš?")
		var cols int
		fmt.Scan(&cols)
    
    totalCards := len(cards.Pairs) * 2 
		row := totalCards / cols

		for r := 0; r < row; r++{
			for c := 0;c < cols; c++{
				fmt.Printf("[%d,%d] ", r+1, c+1)
			}
			fmt.Println()
		}
 
// Nahoře se pouze nachází vizuální rozdělení pro lidi ale aby reálně počítač viděl že vůbec existuje grid s kartami 
// musíme to přeložit i pro něj tímto kódem... 
 grid := make([][]Card,  row) // zde vytvoříte slice o délce row (řádku)
 for r := range grid { 
	 grid[r] = make([]Card, cols) // tady pro každý řádek vytvoříš sloupec o délce cols 
	 for c := range grid[r] {
		 grid[r][c] = Card{Row: r + 1, Col: c + 1, Flipped: false} // zde už nastavuješ čísla a hodnoty jako ve vizuálním 
		 // provedení..
	 }
 }

 var allCards []Card
 for _, pair := range cards.Pairs {
	 allCards = append(allCards, Card{Content: pair.Name,PairID: pair.ID})
	 allCards = append(allCards, Card{Content: pair.Pair,PairID: pair.ID})
 }

 // teď přichází už ta pravá sranda a to je míchání karet.. SPECIAL USE CASE FACT: len(allCards) řekne rand.Shuffle kolik karet má zamíchat. Bez toho by nevěděl kde slice končí.
 rand.Shuffle(len(allCards), func(i, j int){
	 allCards[i],allCards[j] = allCards[j], allCards[i] //Documents and Settings
	  })
    
		i := 0
		for r := range grid {
			for c := range grid[r]{
				grid[r][c].Content = allCards[i].Content
				grid[r][c].PairID = allCards[i].PairID
				i++ 
			}
		}

/*
Pokud budete chtít kód dejme tomu dál kontributovat tato funkce vám zajistí Výpis a potvrzení funkčnosti roztřídění karet tato funkce je zakomentovaná jelikož vyzobrazuje přesné pozice karet které hráč logicky nesmí vidět. 
for r := range grid {
    for c := range grid[r] {
        fmt.Printf("[%s] ", grid[r][c].Content)
    }
    fmt.Println()
} */ 

// Dostáváme se do finále a to je herní smyčka karet
playerScore := 0
pcScore := 0
playerTurn := true

pcMemory := []Card{}


for {
	if playerTurn {
	 fmt.Println("Tvůj tah!")
	 fmt.Println("Zadej řádek")
	 var r1 int
	 fmt.Scan(&r1)
	 fmt.Println("Zadej sloupec")
	 var c1 int 
	 fmt.Scan(&c1)
	 card1 := grid[r1-1][c1-1] // kartu musíme odečíst -1 jedna jelikož pro robota je to v indexu začínáme 0 pro člověka je to 1 protože to tak vidí vizuálně je to jako výtah.. 
	 
	 fmt.Printf("Karta na  [%d,%d]: %s\n", r1,c1, card1.Content)
	 pcMemory = addtoMemory(pcMemory, card1)
	 // teď přidáme druhý tah karty
	 fmt.Println("Vyber druhou kartu!")
	 fmt.Println("Zadej řádek:")
	 var r2 int
	 fmt.Scan(&r2)
	 fmt.Println("Zadej sloupec:")
	 var c2 int
	 fmt.Scan(&c2)
	 card2 := grid[r2-1][c2-1]
	 fmt.Printf("Karta na [%d,%d]: %s\n",r2,c2, card2.Content)
	 pcMemory = addtoMemory(pcMemory, card2)
	if  r1 == r2 && c1 == c2 {   
 fmt.Println("Nemůžeš zadat stejnou dvojčku dvakrát za sebou")
 continue 
	} 
	pcScore, playerScore = checkPair(card1, card2, playerTurn, playerScore, pcScore)
	if card1.PairID == card2.PairID {
    grid[r1-1][c1-1].Flipped = true
    grid[r2-1][c2-1].Flipped = true
}
	}	else {   
	fmt.Println("Tah PC")
  r1 := rand.Intn(row)
	c1 := rand.Intn(cols)
	card1 := grid[r1][c1]
	fmt.Printf("PC si vybral kartu na [%d,%d] a našel %s \n  ",r1+1,c1+1, card1.Content)
	pcMemory =  addtoMemory(pcMemory, card1)
	fmt.Println("Počíta vybírá druhou kartu")
	r2 := rand.Intn(row)
	c2 := rand.Intn(cols)
	card2 := grid[r2][c2]
	fmt.Printf("Pc si vybral kartu na pozici [%d,%d] a našel %s \n", r2+1,c2+1, card2.Content)
	  	if  r1 == r2 && c1 == c2 {   
 fmt.Println("Nemůžeš zadat stejnou dvojčku dvakrát za sebou")
 continue 
   }
	pcScore,playerScore  = checkPair(card1, card2, playerTurn, playerScore, pcScore)
  if card1.PairID == card2.PairID {
    grid[r1][c1].Flipped = true
    grid[r2][c2].Flipped = true
}
} 
  playerTurn = !playerTurn // Pretáčí hodnotu hráče example: když není tah hráče hraje pc true -> false -> true -> false prostě smyčka vole co víc chceš... 
if allFlipped(grid){
	fmt.Printf("Konec hry! Tvoje skóré: %d \n Pc skóré: %d \n ", playerScore, pcScore)
	break 
}
}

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
