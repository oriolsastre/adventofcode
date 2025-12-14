package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

// Bonus: Intent de resoldre l'Advent of Chess del dia 14
// Gens optimitzat
// Millores: No repetir posicions; Assegurar que hi ha prou tempo per arribar a posició final
func adventOfChess() {
	// Iniciar posició
	wKing := King{PieceType: &PieceType{color: true, nom: "King", s: "K"}}
	bKing := King{PieceType: &PieceType{color: false, nom: "King", s: "k"}}
	wQueen := Queen{PieceType: &PieceType{color: true, nom: "Queen", s: "Q"}}
	bQueen := Queen{PieceType: &PieceType{color: false, nom: "Queen", s: "q"}}
	tauler := iniciaTauler(4, 4)

	tauler.board[0][3] = wKing.PieceType.s
	tauler.board[3][3] = wQueen.PieceType.s
	tauler.board[1][0] = bKing.PieceType.s
	tauler.board[2][0] = bQueen.PieceType.s

	moveStack := MovimentStack{}
	primersMoviments := tauler.findPossibleMoves(true)
	for _, move := range primersMoviments {
		notation := "1." + move.toS()
		moveStack.push(Moviment{count: 1, moves: notation, board: move.board, color: move.color})
	}

	// Stack!
	for moveStack.len() > 0 {
		lastMove := moveStack.pop()
		if lastMove.count > 25 {
			continue
		} else {
			if lastMove.count == 20 && lastMove.board.correctPosition() {
				fmt.Printf("Solució: %s\n", lastMove.moves)
				break
			}
			segMov := lastMove.board.findPossibleMoves(!lastMove.color)
			for _, move := range segMov {
				ply := lastMove.count + 1
				moviment := Moviment{count: ply, moves: lastMove.moves + " " + strconv.Itoa(int(math.Ceil(float64(ply)/2))) + "." + move.toS(), board: move.board, color: move.color}
				moveStack.push(moviment)
			}
		}
	}
}

type Board struct {
	xSize int
	ySize int
	board [][]string
}
type Casella struct {
	x int
	y int
}

type PieceType struct {
	nom   string
	s     string
	color bool
}

type King struct {
	*PieceType
}
type Queen struct {
	*PieceType
}
type Move struct {
	board   Board
	color   bool
	piece   string
	casella Casella
}
type Moviment struct {
	count int
	moves string
	board Board
	color bool
}

type MovimentStack []Moviment

func (k King) move(b Board, c Casella) []Casella {
	var destins []Casella
	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if x == 0 && y == 0 {
				continue
			}
			newX := c.x + x
			newY := c.y + y
			casella := Casella{x: newX, y: newY}
			if b.casellaInBoard(casella) && b.board[casella.x][casella.y] == "." {
				destins = append(destins, casella)
			}
		}
	}
	return destins
}
func (q Queen) move(b Board, c Casella) []Casella {
	var destins []Casella
	l, r, u, d, uL, uR, dL, dR := true, true, true, true, true, true, true, true
	for i := 1; i < int(math.Max(float64(b.xSize), float64(b.ySize))); i++ {
		// Horitzontal
		if l {
			newX := c.x - i
			lC := Casella{x: newX, y: c.y}
			if b.casellaInBoard(lC) && b.board[lC.x][lC.y] == "." {
				destins = append(destins, lC)
			} else {
				l = false
			}
		}
		if r {
			newX := c.x + i
			rC := Casella{x: newX, y: c.y}
			if b.casellaInBoard(rC) && b.board[rC.x][rC.y] == "." {
				destins = append(destins, rC)
			} else {
				r = false
			}
		}
		// Vertical
		if u {
			newY := c.y - i
			uC := Casella{x: c.x, y: newY}
			if b.casellaInBoard(uC) && b.board[uC.x][uC.y] == "." {
				destins = append(destins, uC)
			} else {
				u = false
			}
		}
		if d {
			newY := c.y + i
			dC := Casella{x: c.x, y: newY}
			if b.casellaInBoard(dC) && b.board[dC.x][dC.y] == "." {
				destins = append(destins, dC)
			} else {
				d = false
			}
		}
		// Diagonal
		if uL {
			newX, newY := c.x-i, c.y-i
			uLC := Casella{x: newX, y: newY}
			if b.casellaInBoard(uLC) && b.board[uLC.x][uLC.y] == "." {
				destins = append(destins, uLC)
			} else {
				uL = false
			}
		}
		if uR {
			newX, newY := c.x+i, c.y-i
			uRC := Casella{x: newX, y: newY}
			if b.casellaInBoard(uRC) && b.board[uRC.x][uRC.y] == "." {
				destins = append(destins, uRC)
			} else {
				uR = false
			}
		}
		if dL {
			newX, newY := c.x-i, c.y+i
			dLC := Casella{x: newX, y: newY}
			if b.casellaInBoard(dLC) && b.board[dLC.x][dLC.y] == "." {
				destins = append(destins, dLC)
			} else {
				dL = false
			}
		}
		if dR {
			newX, newY := c.x+i, c.y+i
			dRC := Casella{x: newX, y: newY}
			if b.casellaInBoard(dRC) && b.board[dRC.x][dRC.y] == "." {
				destins = append(destins, dRC)
			} else {
				dR = false
			}
		}
	}

	return destins
}
func (q Queen) checking(b Board, c Casella, color bool) bool {
	l, r, u, d, uL, uR, dL, dR := true, true, true, true, true, true, true, true
	var targetKing string
	var targetQueen string
	if color {
		targetKing = "k"
		targetQueen = "q"
	} else {
		targetKing = "K"
		targetQueen = "Q"
	}
	targetPiece := []string{targetKing, targetQueen}
	for i := 1; i < int(math.Max(float64(b.xSize), float64(b.ySize))); i++ {
		// Horitzontal
		if l {
			newX := c.x - i
			lC := Casella{x: newX, y: c.y}
			if b.casellaInBoard(lC) {
				t := b.board[lC.x][lC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					l = false
				}
			}
		}
		if r {
			newX := c.x + i
			rC := Casella{x: newX, y: c.y}
			if b.casellaInBoard(rC) {
				t := b.board[rC.x][rC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					r = false
				}
			}
		}
		// Vertical
		if u {
			newY := c.y - i
			uC := Casella{x: c.x, y: newY}
			if b.casellaInBoard(uC) {
				t := b.board[uC.x][uC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					u = false
				}
			}
		}
		if d {
			newY := c.y + i
			dC := Casella{x: c.x, y: newY}
			if b.casellaInBoard(dC) {
				t := b.board[dC.x][dC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					d = false
				}
			}
		}
		// Diagonal
		if uL {
			newX, newY := c.x-i, c.y-i
			uLC := Casella{x: newX, y: newY}
			if b.casellaInBoard(uLC) {
				t := b.board[uLC.x][uLC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					uL = false
				}
			}
		}
		if uR {
			newX, newY := c.x+i, c.y-i
			uRC := Casella{x: newX, y: newY}
			if b.casellaInBoard(uRC) {
				t := b.board[uRC.x][uRC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					uR = false
				}
			}
		}
		if dL {
			newX, newY := c.x-i, c.y+i
			dLC := Casella{x: newX, y: newY}
			if b.casellaInBoard(dLC) {
				t := b.board[dLC.x][dLC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					dL = false
				}
			}
		}
		if dR {
			newX, newY := c.x+i, c.y+i
			dRC := Casella{x: newX, y: newY}
			if b.casellaInBoard(dRC) {
				t := b.board[dRC.x][dRC.y]
				if slices.Contains(targetPiece, t) {
					return true
				} else if t != "." {
					dR = false
				}
			}
		}
	}
	return false
}

func (b Board) casellaInBoard(c Casella) bool {
	return c.x >= 0 && c.x < b.xSize && c.y >= 0 && c.y < b.ySize
}
func applyMove(b Board, origen Casella, desti Casella) Board {
	newBoard := Board{xSize: b.xSize, ySize: b.ySize, board: make([][]string, b.xSize)}
	for i := range newBoard.board {
		newBoard.board[i] = make([]string, b.ySize)
		copy(newBoard.board[i], b.board[i])
	}
	newBoard.board[desti.x][desti.y] = b.board[origen.x][origen.y]
	newBoard.board[origen.x][origen.y] = "."
	return newBoard
}
func (b Board) findPiece(nom string, color bool) Casella {
	for i := range b.board {
		for j := range b.board[i] {
			source := b.board[i][j]
			if source == "." {
				continue
			} else {
				casella := Casella{x: i, y: j}
				if nom == "King" {
					if color && source == "K" {
						return casella
					} else if !color && source == "k" {
						return casella
					}
				} else if nom == "Queen" {
					if color && source == "Q" {
						return casella
					} else if !color && source == "q" {
						return casella
					}
				}
			}
		}
	}
	panic("")
}
func (b Board) findPossibleMoves(color bool) []Move {
	var moves []Move
	var captures []Casella
	king := King{PieceType: &PieceType{color: color, nom: "King", s: "K"}}
	queen := Queen{PieceType: &PieceType{color: color, nom: "Queen", s: "Q"}}
	kingO := King{PieceType: &PieceType{color: !color, nom: "King", s: "k"}}
	queenO := Queen{PieceType: &PieceType{color: !color, nom: "Queen", s: "q"}}

	kingOC := b.findPiece("King", !color)
	kingOMoves := kingO.move(b, kingOC)
	queenOC := b.findPiece("Queen", !color)
	queenOMoves := queenO.move(b, queenOC)
	captures = slices.Concat(kingOMoves, queenOMoves)

	kingC := b.findPiece("King", color)
	kingMoves := king.move(b, kingC)
	kingMoves = filtraCasella(kingMoves, captures)
	for _, move := range kingMoves {
		resultBoard := applyMove(b, kingC, move)
		moves = append(moves, Move{board: resultBoard, color: color, piece: "K", casella: move})
	}

	queenC := b.findPiece("Queen", color)
	queenMoves := queen.move(b, queenC)
	queenMoves = filtraCasella(queenMoves, captures)
	for _, move := range queenMoves {
		resultBoard := applyMove(b, queenC, move)
		queenChecks := queen.checking(resultBoard, move, color)
		if queenChecks {
			continue
		}
		moves = append(moves, Move{board: resultBoard, color: color, piece: "Q", casella: move})
	}
	return moves
}
func (b Board) correctPosition() bool {
	return b.board[0][0] == "Q" && b.board[3][0] == "K" && b.board[1][3] == "q" && b.board[2][3] == "k"
}
func (b Board) print() {
	for i := range b.board {
		for j := range b.board[i] {
			fmt.Print(b.board[i][j])
		}
		fmt.Println()
	}
}

func (m Move) toS() string {
	files := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	return fmt.Sprintf("%s%s%d", m.piece, files[m.casella.x], m.casella.y+1)
}

func filtraCasella(c1s []Casella, c2s []Casella) []Casella {
	var filtrat []Casella
	for _, c1 := range c1s {
		afegir := true
		for _, c2 := range c2s {
			if c1.x == c2.x && c1.y == c2.y {
				afegir = false
				break
			}
		}
		if afegir {
			filtrat = append(filtrat, c1)
		}
	}
	return filtrat
}

func iniciaTauler(x int, y int) Board {
	var caselles [][]string
	for range x {
		columna := make([]string, y)
		for j := range y {
			columna[j] = "."
		}
		caselles = append(caselles, columna)
	}
	return Board{
		xSize: x,
		ySize: y,
		board: caselles,
	}
}
func (s *MovimentStack) len() int {
	return len(*s)
}
func (s *MovimentStack) pop() Moviment {
	last := (*s)[s.len()-1]
	*s = (*s)[:s.len()-1]
	return last
}
func (s *MovimentStack) push(m Moviment) {
	*s = append(*s, m)
}
