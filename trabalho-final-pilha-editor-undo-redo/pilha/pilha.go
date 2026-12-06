// Package pilha implementa uma Pilha (Stack, LIFO: o último a entrar é o
// primeiro a sair) feita só de nós e ponteiros, sem slices, arrays, maps nem
// pacotes de estruturas prontas.
//
//	topo -> [C] -> [B] -> [A] -> nil
//	         ^ Push e Pop só mexem aqui
//
// Cada nó guarda um valor e um ponteiro para o nó logo abaixo. A pilha só
// conhece o topo; por isso Push, Pop, Peek, IsEmpty e Tamanho custam O(1).
package pilha

import (
	"errors"
	"fmt"
	"strings"
)

// ErrPilhaVazia é devolvido por Pop e Peek quando não há elemento no topo.
var ErrPilhaVazia = errors.New("pilha vazia")

// No é um nó da pilha: guarda um valor e aponta para o nó logo abaixo dele.
// O nó da base aponta para nil.
type No[T any] struct {
	Valor   T
	Proximo *No[T]
}

// Pilha é uma pilha LIFO de valores do tipo T. O valor zero (Pilha[T]{}) já é
// uma pilha vazia pronta para uso; Nova é só uma conveniência.
type Pilha[T any] struct {
	topo    *No[T] // único ponto de acesso à estrutura
	tamanho int    // quantidade de nós, mantida em Push/Pop para Tamanho ser O(1)
}

// Nova devolve uma pilha vazia.
func Nova[T any]() *Pilha[T] {
	return &Pilha[T]{}
}

// Push empilha o valor no topo. O novo nó aponta para o antigo topo e depois
// passa a ser o topo. Custo: O(1).
func (p *Pilha[T]) Push(valor T) {
	p.topo = &No[T]{Valor: valor, Proximo: p.topo}
	p.tamanho++
}

// Pop remove o nó do topo e devolve o seu valor. O topo passa a ser o nó que
// estava logo abaixo. Em pilha vazia devolve o valor zero e ErrPilhaVazia.
// Custo: O(1).
func (p *Pilha[T]) Pop() (T, error) {
	var zero T
	if p.topo == nil {
		return zero, ErrPilhaVazia
	}
	removido := p.topo
	p.topo = removido.Proximo
	removido.Proximo = nil // desliga o nó removido do resto da pilha
	p.tamanho--
	return removido.Valor, nil
}

// Peek devolve o valor do topo sem removê-lo. Em pilha vazia devolve o valor
// zero e ErrPilhaVazia. Custo: O(1).
func (p *Pilha[T]) Peek() (T, error) {
	var zero T
	if p.topo == nil {
		return zero, ErrPilhaVazia
	}
	return p.topo.Valor, nil
}

// IsEmpty informa se a pilha está vazia (verificação de vacuidade).
// Custo: O(1).
func (p *Pilha[T]) IsEmpty() bool {
	return p.topo == nil
}

// Tamanho devolve a quantidade de elementos. Custo: O(1).
func (p *Pilha[T]) Tamanho() int {
	return p.tamanho
}

// Esvaziar descarta todos os elementos de uma vez: basta o topo deixar de
// apontar para eles. Custo: O(1) (a memória é recuperada pelo coletor de lixo).
func (p *Pilha[T]) Esvaziar() {
	p.topo = nil
	p.tamanho = 0
}

// Exibir devolve o estado atual da pilha, um elemento por linha, do topo para
// a base, numerados pela ordem de chegada (1 = base). Cada valor é formatado
// com %v, então usa o método String() do elemento quando ele existe.
// Custo: O(n), pois percorre todos os nós.
func (p *Pilha[T]) Exibir() string {
	if p.topo == nil {
		return "(pilha vazia)"
	}

	var texto strings.Builder
	posicao := p.tamanho
	for no := p.topo; no != nil; no = no.Proximo {
		if no != p.topo {
			texto.WriteString("\n")
		}
		fmt.Fprintf(&texto, "[%d] %v", posicao, no.Valor)

		switch {
		case no == p.topo && no.Proximo == nil:
			texto.WriteString("  <- topo e base")
		case no == p.topo:
			texto.WriteString("  <- topo")
		case no.Proximo == nil:
			texto.WriteString("  <- base")
		}
		posicao--
	}
	return texto.String()
}
