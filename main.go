package main

import (
	"fmt"
	"math/rand"
)

// Carta
type Card struct {
	Color string
	Value string
}

// Jugador
type Player struct {
	Name string
	Hand []Card
}

// Juego
type Game struct {
	Deck        []Card
	Players     []Player
	DiscardPile []Card
	Turn        int
}

// Crear mazo
func (g *Game) InitDeck() {

	colors := []string{"Rojo", "Verde", "Azul", "Amarillo"}
	values := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

	for _, c := range colors {
		for _, v := range values {

			g.Deck = append(g.Deck, Card{
				Color: c,
				Value: v,
			})
		}
	}

	// Mezclar cartas
	rand.Shuffle(len(g.Deck), func(i, j int) {
		g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i]
	})
}

// Repartir cartas
func (g *Game) DealCards() {

	for i := 0; i < 5; i++ {

		for j := range g.Players {

			card := g.DrawCard()

			g.Players[j].Hand = append(g.Players[j].Hand, card)
		}
	}

	// Primera carta en la mesa
	g.DiscardPile = append(g.DiscardPile, g.DrawCard())
}

// Robar carta
func (g *Game) DrawCard() Card {

	if len(g.Deck) == 0 {
		return Card{}
	}

	card := g.Deck[0]

	g.Deck = g.Deck[1:]

	return card
}

// Validar carta
func IsValid(card Card, top Card) bool {

	return card.Color == top.Color || card.Value == top.Value
}

// Turno del jugador
func (g *Game) PlayTurn() {

	player := &g.Players[g.Turn]

	fmt.Println("\n======================")
	fmt.Println("Turno de:", player.Name)

	top := g.DiscardPile[len(g.DiscardPile)-1]

	fmt.Println("Carta en mesa:", top.Color, top.Value)

	fmt.Println("Cartas del jugador:")

	for i, c := range player.Hand {
		fmt.Printf("%d -> %s %s\n", i, c.Color, c.Value)
	}

	// Revisar si tiene cartas válidas
	canPlay := false

	for _, c := range player.Hand {

		if IsValid(c, top) {
			canPlay = true
			break
		}
	}

	// Si no puede jugar roba carta
	if !canPlay {

		fmt.Println(player.Name, "no tiene cartas válidas")
		fmt.Println(player.Name, "robó una carta")

		card := g.DrawCard()

		player.Hand = append(player.Hand, card)

		return
	}

	// Seleccionar carta manualmente
	var choice int

	fmt.Print("Selecciona una carta: ")
	fmt.Scan(&choice)

	// Validar posición
	if choice < 0 || choice >= len(player.Hand) {

		fmt.Println("Carta inválida")
		return
	}

	selected := player.Hand[choice]

	// Validar si puede jugarse
	if IsValid(selected, top) {

		fmt.Println(player.Name, "jugó:", selected.Color, selected.Value)

		g.DiscardPile = append(g.DiscardPile, selected)

		player.Hand = append(player.Hand[:choice], player.Hand[choice+1:]...)

	} else {

		fmt.Println("No puedes jugar esa carta")
	}
}

// Cambiar turno
func (g *Game) NextTurn() {

	g.Turn = (g.Turn + 1) % len(g.Players)
}

func main() {

	game := Game{
		Players: []Player{
			{Name: "Brian Cruz"},
			{Name: "Jorge Nitales"},
		},
	}

	game.InitDeck()

	game.DealCards()

	// Juego principal
	for {

		game.PlayTurn()

		// Verificar ganador
		if len(game.Players[game.Turn].Hand) == 0 {

			fmt.Println("\n======================")
			fmt.Println("GANADOR:", game.Players[game.Turn].Name)

			break
		}

		game.NextTurn()
	}
}
