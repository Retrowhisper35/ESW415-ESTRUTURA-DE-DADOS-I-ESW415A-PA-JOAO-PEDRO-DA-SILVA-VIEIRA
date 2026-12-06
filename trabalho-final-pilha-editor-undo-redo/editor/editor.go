// Package editor é a camada de lógica da aplicação: um editor de texto simples
// com Desfazer e Refazer, construído sobre duas pilhas (pacote pilha).
//
//	Inserir / Apagar --Push--> [ pilha DESFAZER ]
//	Desfazer: Pop de DESFAZER, reverte o efeito, Push em REFAZER
//	Refazer:  Pop de REFAZER,  aplica de novo,   Push em DESFAZER
//	Ação nova: esvazia REFAZER (o "futuro" desfeito deixa de existir)
//
// Este pacote não imprime nada nem lê o teclado: a interface fica no pacote cli.
package editor

import (
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA/trabalho-final-pilha-editor-undo-redo/pilha"
)

// LimiteTextoPorAcao é o máximo de caracteres de uma única inserção.
const LimiteTextoPorAcao = 1000

// Erros que o editor devolve. Quem chama pode testá-los com errors.Is; a
// mensagem completa (Error()) já é clara o bastante para mostrar ao usuário.
var (
	ErrNadaParaDesfazer       = errors.New("não há nenhuma ação para desfazer")
	ErrNadaParaRefazer        = errors.New("não há nenhuma ação para refazer")
	ErrTextoVazio             = errors.New("o texto não pode ser vazio")
	ErrTextoInvalido          = errors.New("o texto tem caracteres inválidos")
	ErrTextoLongo             = errors.New("texto longo demais")
	ErrPosicaoInvalida        = errors.New("posição fora do texto")
	ErrQuantidadeInvalida     = errors.New("quantidade inválida")
	ErrIntervaloInvalido      = errors.New("o trecho passa do fim do texto")
	ErrEditorVazio            = errors.New("o texto está vazio: não há o que apagar")
	ErrHistoricoInconsistente = errors.New("histórico de ações inconsistente")
)

// Editor guarda o texto e as duas pilhas de ações.
//
// Todas as posições e quantidades são em caracteres (não em bytes), a partir
// de 0, então acentos e emoji contam como um caractere só.
type Editor struct {
	texto    string
	desfazer *pilha.Pilha[Acao] // ações já feitas; o topo é a próxima a desfazer
	refazer  *pilha.Pilha[Acao] // ações desfeitas; o topo é a próxima a refazer
}

// Novo devolve um editor com texto vazio e as duas pilhas vazias.
func Novo() *Editor {
	return &Editor{
		desfazer: pilha.Nova[Acao](),
		refazer:  pilha.Nova[Acao](),
	}
}

// Texto devolve o texto atual.
func (e *Editor) Texto() string { return e.texto }

// Tamanho devolve a quantidade de caracteres do texto atual.
func (e *Editor) Tamanho() int { return utf8.RuneCountInString(e.texto) }

// Inserir coloca texto na posição indicada (0 = começo, Tamanho() = fim).
// Uma inserção válida é uma ação nova: vai para a pilha Desfazer e esvazia
// Refazer. Uma inserção inválida devolve erro e não muda nada.
func (e *Editor) Inserir(posicao int, texto string) error {
	if err := ValidarTexto(texto); err != nil {
		return err
	}
	if total := e.Tamanho(); posicao < 0 || posicao > total {
		return fmt.Errorf("%w: use de 0 a %d", ErrPosicaoInvalida, total)
	}
	return e.registrar(Acao{Tipo: Insercao, Posicao: posicao, Texto: texto})
}

// Apagar remove 'quantidade' caracteres a partir de 'posicao' e devolve o
// trecho removido. Uma remoção válida é uma ação nova (vai para Desfazer e
// esvazia Refazer); uma inválida devolve erro e não muda nada.
func (e *Editor) Apagar(posicao, quantidade int) (string, error) {
	total := e.Tamanho()
	switch {
	case total == 0:
		return "", ErrEditorVazio
	case quantidade < 1:
		return "", fmt.Errorf("%w: informe pelo menos 1 caractere", ErrQuantidadeInvalida)
	case posicao < 0 || posicao >= total:
		return "", fmt.Errorf("%w: use de 0 a %d", ErrPosicaoInvalida, total-1)
	case quantidade > total-posicao: // escrito assim para não estourar o inteiro em posicao+quantidade
		return "", fmt.Errorf("%w: a partir da posição %d restam só %d caracteres", ErrIntervaloInvalido, posicao, total-posicao)
	}

	inicio, fim := limites(e.texto, posicao, quantidade)
	removido := e.texto[inicio:fim]
	if err := e.registrar(Acao{Tipo: Remocao, Posicao: posicao, Texto: removido}); err != nil {
		return "", err
	}
	return removido, nil
}

// Desfazer reverte a última ação: faz Pop na pilha Desfazer, aplica o efeito
// contrário no texto e faz Push da ação na pilha Refazer. Devolve a ação que
// foi desfeita, ou ErrNadaParaDesfazer se a pilha estiver vazia.
func (e *Editor) Desfazer() (Acao, error) {
	acao, err := e.desfazer.Pop()
	if err != nil {
		return Acao{}, ErrNadaParaDesfazer
	}
	if err := e.aplicar(acao.Inversa()); err != nil {
		e.desfazer.Push(acao) // nada foi alterado: a ação volta para o topo
		return Acao{}, fmt.Errorf("%w: %v", ErrHistoricoInconsistente, err)
	}
	e.refazer.Push(acao)
	return acao, nil
}

// Refazer reaplica a última ação desfeita: faz Pop na pilha Refazer, aplica a
// ação no texto e faz Push dela na pilha Desfazer. Devolve a ação refeita, ou
// ErrNadaParaRefazer se a pilha estiver vazia.
func (e *Editor) Refazer() (Acao, error) {
	acao, err := e.refazer.Pop()
	if err != nil {
		return Acao{}, ErrNadaParaRefazer
	}
	if err := e.aplicar(acao); err != nil {
		e.refazer.Push(acao) // nada foi alterado: a ação volta para o topo
		return Acao{}, fmt.Errorf("%w: %v", ErrHistoricoInconsistente, err)
	}
	e.desfazer.Push(acao)
	return acao, nil
}

// Reiniciar apaga o texto e esvazia as duas pilhas.
func (e *Editor) Reiniciar() {
	e.texto = ""
	e.desfazer.Esvaziar()
	e.refazer.Esvaziar()
}

// ---- consultas às pilhas (só leitura; usadas pela interface) ----

// DesfazerVazia é o IsEmpty da pilha Desfazer.
func (e *Editor) DesfazerVazia() bool { return e.desfazer.IsEmpty() }

// RefazerVazia é o IsEmpty da pilha Refazer.
func (e *Editor) RefazerVazia() bool { return e.refazer.IsEmpty() }

// TopoDesfazer é o Peek da pilha Desfazer: mostra a próxima ação a ser
// desfeita sem removê-la. Devolve ErrNadaParaDesfazer se não houver nenhuma.
func (e *Editor) TopoDesfazer() (Acao, error) {
	acao, err := e.desfazer.Peek()
	if err != nil {
		return Acao{}, ErrNadaParaDesfazer
	}
	return acao, nil
}

// TopoRefazer é o Peek da pilha Refazer: mostra a próxima ação a ser refeita
// sem removê-la. Devolve ErrNadaParaRefazer se não houver nenhuma.
func (e *Editor) TopoRefazer() (Acao, error) {
	acao, err := e.refazer.Peek()
	if err != nil {
		return Acao{}, ErrNadaParaRefazer
	}
	return acao, nil
}

// QtdDesfazer devolve quantas ações a pilha Desfazer guarda.
func (e *Editor) QtdDesfazer() int { return e.desfazer.Tamanho() }

// QtdRefazer devolve quantas ações a pilha Refazer guarda.
func (e *Editor) QtdRefazer() int { return e.refazer.Tamanho() }

// EstadoDesfazer devolve o desenho da pilha Desfazer, do topo para a base.
func (e *Editor) EstadoDesfazer() string { return e.desfazer.Exibir() }

// EstadoRefazer devolve o desenho da pilha Refazer, do topo para a base.
func (e *Editor) EstadoRefazer() string { return e.refazer.Exibir() }

// ---- internos ----

// registrar aplica uma ação nova e, só se der certo, a empilha em Desfazer e
// esvazia Refazer.
func (e *Editor) registrar(acao Acao) error {
	if err := e.aplicar(acao); err != nil {
		return err
	}
	e.desfazer.Push(acao)
	e.refazer.Esvaziar()
	return nil
}

// aplicar executa a ação sobre o texto. Verifica tudo antes de alterar, então
// em caso de erro o texto fica intacto. Numa remoção, confere também que o
// trecho que está no texto é mesmo o registrado na ação.
func (e *Editor) aplicar(a Acao) error {
	total := e.Tamanho()
	quantidade := utf8.RuneCountInString(a.Texto)

	switch a.Tipo {
	case Insercao:
		if a.Posicao < 0 || a.Posicao > total {
			return fmt.Errorf("%w: inserir na posição %d com %d caracteres no texto", ErrPosicaoInvalida, a.Posicao, total)
		}
		corte := deslocamento(e.texto, a.Posicao)
		e.texto = e.texto[:corte] + a.Texto + e.texto[corte:]

	case Remocao:
		if a.Posicao < 0 || a.Posicao > total || quantidade > total-a.Posicao {
			return fmt.Errorf("%w: apagar %d caracteres a partir da posição %d com %d caracteres no texto", ErrIntervaloInvalido, quantidade, a.Posicao, total)
		}
		inicio, fim := limites(e.texto, a.Posicao, quantidade)
		if encontrado := e.texto[inicio:fim]; encontrado != a.Texto {
			return fmt.Errorf("na posição %d está %q e não %q", a.Posicao, encontrado, a.Texto)
		}
		e.texto = e.texto[:inicio] + e.texto[fim:]
	}
	return nil
}

// ValidarTexto confere o texto de uma inserção: não vazio, UTF-8 válido, sem
// caracteres de controle (tabulação, quebra de linha, ESC...) e com no máximo
// LimiteTextoPorAcao caracteres.
func ValidarTexto(texto string) error {
	if texto == "" {
		return ErrTextoVazio
	}
	if !utf8.ValidString(texto) {
		return fmt.Errorf("%w: não está em UTF-8 (se veio de um arquivo, salve-o como UTF-8)", ErrTextoInvalido)
	}
	quantidade := 0
	for _, r := range texto {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: tabulação, escape e outros caracteres de controle não são aceitos", ErrTextoInvalido)
		}
		quantidade++
		if quantidade > LimiteTextoPorAcao {
			return fmt.Errorf("%w: no máximo %d caracteres por ação", ErrTextoLongo, LimiteTextoPorAcao)
		}
	}
	return nil
}

// deslocamento converte o índice de um caractere no índice do byte onde ele
// começa. Com indice igual à quantidade de caracteres, devolve len(s).
func deslocamento(s string, indice int) int {
	n := 0
	for i := range s { // i é o índice em bytes onde cada caractere começa
		if n == indice {
			return i
		}
		n++
	}
	return len(s)
}

// limites devolve os índices em bytes [inicio, fim) do trecho que começa no
// caractere 'posicao' e tem 'quantidade' caracteres. O trecho precisa caber
// no texto (quem chama já verificou).
func limites(texto string, posicao, quantidade int) (inicio, fim int) {
	inicio = deslocamento(texto, posicao)
	fim = inicio + deslocamento(texto[inicio:], quantidade)
	return inicio, fim
}
