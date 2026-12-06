package editor

import "fmt"

// TipoAcao diz o que uma Acao fez com o texto.
type TipoAcao int

const (
	// Insercao: um trecho foi inserido no texto.
	Insercao TipoAcao = iota
	// Remocao: um trecho foi apagado do texto.
	Remocao
)

// Acao é o que cada nó das pilhas de Desfazer e Refazer guarda: o suficiente
// para aplicar a ação de novo ou para reverter o seu efeito.
type Acao struct {
	Tipo    TipoAcao
	Posicao int    // índice em caracteres (não em bytes), a partir de 0
	Texto   string // trecho inserido, ou trecho que foi apagado
}

// Inversa devolve a ação que reverte esta: uma inserção vira a remoção do
// mesmo trecho na mesma posição, e uma remoção vira a reinserção dele.
func (a Acao) Inversa() Acao {
	if a.Tipo == Insercao {
		a.Tipo = Remocao
	} else {
		a.Tipo = Insercao
	}
	return a
}

// limiteResumo é a quantidade máxima de caracteres do texto que String mostra.
const limiteResumo = 12

// String descreve a ação numa linha, como aparece nos painéis das pilhas:
//
//	Inserir "Olá" @0
//	Apagar "!" @9
//
// Textos com mais de 12 caracteres são abreviados (Inserir "abcdefghijkl"... @0)
// para o painel caber no terminal.
func (a Acao) String() string {
	verbo := "Inserir"
	if a.Tipo == Remocao {
		verbo = "Apagar"
	}
	texto, abreviado := resumir(a.Texto, limiteResumo)
	reticencias := ""
	if abreviado {
		reticencias = "..."
	}
	return fmt.Sprintf("%s %q%s @%d", verbo, texto, reticencias, a.Posicao)
}

// resumir devolve até 'limite' caracteres do começo de texto (contados em
// caracteres, nunca cortando um caractere ao meio) e se houve corte.
func resumir(texto string, limite int) (string, bool) {
	n := 0
	for i := range texto { // i é o índice em bytes onde cada caractere começa
		if n == limite {
			return texto[:i], true
		}
		n++
	}
	return texto, false
}
