package pilha

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// Cada teste diz, no comentário, qual defeito de implementação ele pegaria.

// empilhar faz Push de cada valor na ordem dada (o último fica no topo).
func empilhar[T any](p *Pilha[T], valores ...T) {
	for _, v := range valores {
		p.Push(v)
	}
}

// Defeito pego: Pop devolver o elemento mais antigo (comportamento de fila)
// ou qualquer outro que não seja o topo.
func TestPopDevolveElementosEmOrdemLIFO(t *testing.T) {
	p := Nova[int]()
	empilhar(p, 1, 2, 3)

	for _, esperado := range []int{3, 2, 1} {
		got, err := p.Pop()
		if err != nil {
			t.Fatalf("Pop() devolveu erro inesperado: %v", err)
		}
		if got != esperado {
			t.Fatalf("Pop() = %d, esperado %d (o último a entrar é o primeiro a sair)", got, esperado)
		}
	}
}

// Defeito pego: Pop em pilha vazia derrubar o programa (ponteiro nulo) ou
// devolver um valor qualquer sem avisar que não havia nada.
func TestPopEmPilhaVaziaDevolveErroEValorZero(t *testing.T) {
	p := Nova[string]()

	got, err := p.Pop()

	if !errors.Is(err, ErrPilhaVazia) {
		t.Fatalf("Pop() em pilha vazia: erro = %v, esperado ErrPilhaVazia", err)
	}
	if got != "" {
		t.Fatalf("Pop() em pilha vazia devolveu %q, esperado o valor zero", got)
	}
}

// Defeito pego: um Pop que falha ainda mexer no contador (tamanho -1) ou
// deixar a pilha num estado que impede usá-la depois.
func TestPopQueFalhaNaoEstragaAPilha(t *testing.T) {
	p := Nova[int]()

	_, _ = p.Pop()

	if p.Tamanho() != 0 {
		t.Fatalf("Tamanho() = %d depois de Pop falho, esperado 0", p.Tamanho())
	}
	p.Push(7)
	got, err := p.Pop()
	if err != nil || got != 7 {
		t.Fatalf("depois de um Pop falho, Push(7)+Pop() = (%d, %v), esperado (7, nil)", got, err)
	}
}

// Defeito pego: Peek remover o elemento (virar um Pop) ou olhar o elemento errado.
func TestPeekMostraOTopoSemRemover(t *testing.T) {
	p := Nova[string]()
	empilhar(p, "base", "meio", "topo")

	for i := 0; i < 2; i++ {
		got, err := p.Peek()
		if err != nil {
			t.Fatalf("Peek() devolveu erro inesperado: %v", err)
		}
		if got != "topo" {
			t.Fatalf("Peek() = %q, esperado \"topo\"", got)
		}
	}
	if p.Tamanho() != 3 {
		t.Fatalf("Peek() alterou o tamanho: %d, esperado 3", p.Tamanho())
	}
	if got, _ := p.Pop(); got != "topo" {
		t.Fatalf("Pop() depois de Peek() = %q, esperado \"topo\"", got)
	}
}

// Defeito pego: Peek em pilha vazia derrubar o programa.
func TestPeekEmPilhaVaziaDevolveErro(t *testing.T) {
	p := Nova[int]()

	got, err := p.Peek()

	if !errors.Is(err, ErrPilhaVazia) {
		t.Fatalf("Peek() em pilha vazia: erro = %v, esperado ErrPilhaVazia", err)
	}
	if got != 0 {
		t.Fatalf("Peek() em pilha vazia devolveu %d, esperado o valor zero", got)
	}
}

// Defeito pego: IsEmpty depender de um estado desatualizado (por exemplo,
// continuar "vazia" depois do primeiro Push ou "cheia" depois do último Pop).
func TestIsEmptyAcompanhaPushEPop(t *testing.T) {
	p := Nova[int]()
	if !p.IsEmpty() {
		t.Fatal("pilha nova deveria estar vazia")
	}

	p.Push(1)
	if p.IsEmpty() {
		t.Fatal("pilha com 1 elemento não deveria estar vazia")
	}

	_, _ = p.Pop()
	if !p.IsEmpty() {
		t.Fatal("pilha deveria voltar a ficar vazia depois do último Pop")
	}
}

// Defeito pego: contador de tamanho esquecido em Push, Pop ou Esvaziar.
func TestTamanhoAcompanhaAsOperacoes(t *testing.T) {
	p := Nova[int]()
	passos := []struct {
		operacao string
		aplicar  func()
		esperado int
	}{
		{"Push", func() { p.Push(10) }, 1},
		{"Push", func() { p.Push(20) }, 2},
		{"Peek", func() { _, _ = p.Peek() }, 2},
		{"Pop", func() { _, _ = p.Pop() }, 1},
		{"Push", func() { p.Push(30) }, 2},
		{"Esvaziar", func() { p.Esvaziar() }, 0},
	}

	for i, passo := range passos {
		passo.aplicar()
		if got := p.Tamanho(); got != passo.esperado {
			t.Fatalf("passo %d (%s): Tamanho() = %d, esperado %d", i+1, passo.operacao, got, passo.esperado)
		}
	}
}

// Defeito pego: Esvaziar deixar elementos para trás ou deixar a pilha
// inutilizável depois.
func TestEsvaziarDescartaTudoEAPilhaContinuaUsavel(t *testing.T) {
	p := Nova[string]()
	empilhar(p, "a", "b", "c")

	p.Esvaziar()

	if !p.IsEmpty() {
		t.Fatal("pilha deveria estar vazia depois de Esvaziar")
	}
	if _, err := p.Pop(); !errors.Is(err, ErrPilhaVazia) {
		t.Fatalf("Pop() depois de Esvaziar: erro = %v, esperado ErrPilhaVazia", err)
	}
	p.Push("novo")
	if got, err := p.Pop(); err != nil || got != "novo" {
		t.Fatalf("Push+Pop depois de Esvaziar = (%q, %v), esperado (\"novo\", nil)", got, err)
	}
}

// Defeito pego: exigir que a pilha tenha sido criada por Nova (por exemplo,
// depender de algo inicializado só no construtor).
func TestPilhaDoValorZeroJaFunciona(t *testing.T) {
	var p Pilha[string]

	p.Push("x")

	if got, err := p.Pop(); err != nil || got != "x" {
		t.Fatalf("Pop() = (%q, %v), esperado (\"x\", nil)", got, err)
	}
}

// Este é o requisito do trabalho: a pilha é feita só de nós e ponteiros.
// Defeito pego: Push que não liga o novo nó ao topo anterior (os de baixo se
// perderiam) e Pop que devolve o valor mas não move o topo para o nó de baixo.
func TestPilhaEhFormadaPorNosLigadosDoTopoParaABase(t *testing.T) {
	p := Nova[string]()
	empilhar(p, "A", "B", "C")

	if p.topo == nil || p.topo.Valor != "C" {
		t.Fatalf("o topo deveria ser o nó com C")
	}
	meio := p.topo.Proximo
	if meio == nil || meio.Valor != "B" {
		t.Fatalf("o nó abaixo do topo deveria guardar B")
	}
	base := meio.Proximo
	if base == nil || base.Valor != "A" {
		t.Fatalf("o nó da base deveria guardar A")
	}
	if base.Proximo != nil {
		t.Fatalf("o nó da base deveria apontar para nil")
	}

	if _, err := p.Pop(); err != nil {
		t.Fatalf("Pop() devolveu erro inesperado: %v", err)
	}
	if p.topo != meio {
		t.Fatalf("depois do Pop, o topo deveria ser o nó que estava logo abaixo")
	}
}

// Defeito pego: ordem invertida (base primeiro), numeração errada ou marcas
// de topo/base faltando.
func TestExibirMostraDoTopoParaABaseComMarcas(t *testing.T) {
	casos := []struct {
		nome     string
		valores  []string
		esperado string
	}{
		{"vazia", nil, "(pilha vazia)"},
		{"um elemento é topo e base", []string{"A"}, "[1] A  <- topo e base"},
		{"vários, do topo para a base", []string{"A", "B", "C"}, "[3] C  <- topo\n[2] B\n[1] A  <- base"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := Nova[string]()
			empilhar(p, c.valores...)

			if got := p.Exibir(); got != c.esperado {
				t.Fatalf("Exibir() =\n%s\nesperado:\n%s", got, c.esperado)
			}
		})
	}
}

type etiqueta struct{ numero int }

func (e etiqueta) String() string { return fmt.Sprintf("etiqueta nº %d", e.numero) }

// Defeito pego: formatar o elemento sem usar o seu String() (apareceria
// {numero:7}). A interface do editor depende disso para mostrar as ações.
func TestExibirUsaOStringDoElemento(t *testing.T) {
	p := Nova[etiqueta]()
	p.Push(etiqueta{numero: 7})

	esperado := "[1] etiqueta nº 7  <- topo e base"
	if got := p.Exibir(); got != esperado {
		t.Fatalf("Exibir() = %q, esperado %q", got, esperado)
	}
}

// Defeito pego: Push ou Pop que percorre a pilha (custo O(n)): com 200 mil
// elementos o tempo explodiria. Também confere a ordem em escala.
func TestMuitosElementosMantemAOrdemEOsCustosConstantes(t *testing.T) {
	const n = 200000
	inicio := time.Now()

	p := Nova[int]()
	for i := 0; i < n; i++ {
		p.Push(i)
	}
	if p.Tamanho() != n {
		t.Fatalf("Tamanho() = %d, esperado %d", p.Tamanho(), n)
	}
	for i := n - 1; i >= 0; i-- {
		got, err := p.Pop()
		if err != nil || got != i {
			t.Fatalf("Pop() = (%d, %v), esperado (%d, nil)", got, err, i)
		}
	}

	if gasto := time.Since(inicio); gasto > 3*time.Second {
		t.Fatalf("%d Push + %d Pop levaram %v: cada operação deveria custar O(1)", n, n, gasto)
	}
}

// Documentação executável: o resultado abaixo é verificado pelo "go test".
func ExamplePilha() {
	p := Nova[string]()
	p.Push("Olá")
	p.Push("mundo")
	p.Push("!")

	fmt.Println(p.Exibir())
	topo, _ := p.Pop()
	fmt.Printf("Pop devolveu %q\n", topo)
	// Output:
	// [3] !  <- topo
	// [2] mundo
	// [1] Olá  <- base
	// Pop devolveu "!"
}

// O custo de Push+Pop não deve depender do tamanho do histórico: os três
// tamanhos abaixo devem dar tempos parecidos (ver "go test -bench").
func BenchmarkPushPop(b *testing.B) {
	for _, historico := range []int{10, 1000, 100000} {
		b.Run(fmt.Sprintf("historico=%d", historico), func(b *testing.B) {
			p := Nova[int]()
			for i := 0; i < historico; i++ {
				p.Push(i)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p.Push(i)
				_, _ = p.Pop()
			}
		})
	}
}
