package cli

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA/trabalho-final-pilha-editor-undo-redo/editor"
)

// Este arquivo só monta textos (não lê nem escreve nada): recebe o estado do
// editor e devolve as telas como string. Por isso é fácil de testar.

const (
	// linhaDivisoria separa as áreas da tela.
	linhaDivisoria = "------------------------------------------------------------------\n"

	// separadorColunas fica entre as duas pilhas no layout lado a lado.
	separadorColunas = "  |  "

	// larguraMaximaLadoALado é a largura total (em caracteres) a partir da qual
	// o layout lado a lado não cabe e as pilhas passam a ser mostradas uma
	// sobre a outra.
	larguraMaximaLadoALado = 100

	// limiteRegua é o maior texto que ganha a régua de posições.
	limiteRegua = 60
)

// painelEstado monta a tela de estado: o texto, as duas pilhas e a próxima
// ação de cada uma (o Peek de cada pilha).
func painelEstado(ed *editor.Editor, vertical bool) string {
	var tela strings.Builder
	tela.WriteString(linhaDivisoria)
	tela.WriteString(painelTexto(ed.Texto()))
	tela.WriteString(linhaDivisoria)
	tela.WriteString(painelPilhas(
		fmt.Sprintf("PILHA DESFAZER (%d)", ed.QtdDesfazer()), ed.EstadoDesfazer(),
		fmt.Sprintf("PILHA REFAZER (%d)", ed.QtdRefazer()), ed.EstadoRefazer(),
		vertical,
	))
	tela.WriteString(linhaDivisoria)
	tela.WriteString("  Próxima a desfazer (Peek): " + descreverTopo(ed.TopoDesfazer, "nenhuma (pilha vazia)") + "\n")
	tela.WriteString("  Próxima a refazer  (Peek): " + descreverTopo(ed.TopoRefazer, "nenhuma (pilha vazia)") + "\n")
	tela.WriteString(linhaDivisoria)
	return tela.String()
}

// descreverTopo mostra a ação do topo de uma pilha (Peek) ou, se a pilha
// estiver vazia, o texto 'vazia'.
func descreverTopo(topo func() (editor.Acao, error), vazia string) string {
	acao, err := topo()
	if err != nil {
		return vazia
	}
	return acao.String()
}

// painelTexto mostra o texto entre barras (para os espaços das pontas ficarem
// visíveis) e, quando ele cabe na linha, uma régua com o índice de cada
// caractere, que é o que o usuário digita para escolher uma posição.
func painelTexto(texto string) string {
	total := utf8.RuneCountInString(texto)

	var painel strings.Builder
	fmt.Fprintf(&painel, "TEXTO (%s):\n", contar(total, "caractere", "caracteres"))
	if total == 0 {
		painel.WriteString("  (texto vazio)\n")
		return painel.String()
	}
	fmt.Fprintf(&painel, "  |%s|\n", texto)

	if total > limiteRegua {
		fmt.Fprintf(&painel, "  (régua de posições omitida: texto com mais de %d caracteres)\n", limiteRegua)
		return painel.String()
	}

	if total > 10 { // linha das dezenas: 0 sob o caractere 0, 1 sob o 10, 2 sob o 20...
		var dezenas strings.Builder
		for i := 0; i < total; i++ {
			if i%10 == 0 {
				dezenas.WriteString(strconv.Itoa(i / 10))
			} else {
				dezenas.WriteByte(' ')
			}
		}
		painel.WriteString("   " + strings.TrimRight(dezenas.String(), " ") + "\n")
	}
	var unidades strings.Builder
	for i := 0; i < total; i++ {
		unidades.WriteString(strconv.Itoa(i % 10))
	}
	painel.WriteString("   " + unidades.String() + "\n")
	return painel.String()
}

// painelPilhas mostra as duas pilhas lado a lado ou, se o usuário pediu o
// layout vertical ou se não couberem na largura máxima, uma sobre a outra.
func painelPilhas(tituloEsq, corpoEsq, tituloDir, corpoDir string, vertical bool) string {
	if !vertical {
		largura := 2 + larguraMaior(tituloEsq+"\n"+corpoEsq) +
			utf8.RuneCountInString(separadorColunas) +
			larguraMaior(tituloDir+"\n"+corpoDir)
		if largura <= larguraMaximaLadoALado {
			return colunas(tituloEsq, corpoEsq, tituloDir, corpoDir)
		}
	}
	return empilhadas(tituloEsq, corpoEsq, tituloDir, corpoDir)
}

// colunas desenha as duas pilhas lado a lado, linha a linha. A coluna da
// esquerda é preenchida com espaços até a largura da sua linha mais larga
// (medida em caracteres, não em bytes, por causa dos acentos).
func colunas(tituloEsq, corpoEsq, tituloDir, corpoDir string) string {
	esq := tituloEsq + "\n" + corpoEsq
	dir := tituloDir + "\n" + corpoDir
	largura := larguraMaior(esq)

	var tela strings.Builder
	for esq != "" || dir != "" {
		var linhaEsq, linhaDir string
		linhaEsq, esq, _ = strings.Cut(esq, "\n")
		linhaDir, dir, _ = strings.Cut(dir, "\n")

		preenchimento := strings.Repeat(" ", largura-utf8.RuneCountInString(linhaEsq))
		linha := "  " + linhaEsq + preenchimento + separadorColunas + linhaDir
		tela.WriteString(strings.TrimRight(linha, " ") + "\n")
	}
	return tela.String()
}

// empilhadas desenha uma pilha sobre a outra, com uma linha em branco entre elas.
func empilhadas(tituloEsq, corpoEsq, tituloDir, corpoDir string) string {
	return bloco(tituloEsq, corpoEsq) + "\n" + bloco(tituloDir, corpoDir)
}

// bloco escreve um título e as linhas do corpo, todos recuados em 2 espaços.
func bloco(titulo, corpo string) string {
	var tela strings.Builder
	tela.WriteString("  " + titulo + "\n")
	for corpo != "" {
		var linha string
		linha, corpo, _ = strings.Cut(corpo, "\n")
		tela.WriteString("  " + linha + "\n")
	}
	return tela.String()
}

// larguraMaior devolve a largura, em caracteres, da linha mais larga de um
// texto de várias linhas.
func larguraMaior(texto string) int {
	maior := 0
	for texto != "" {
		var linha string
		linha, texto, _ = strings.Cut(texto, "\n")
		if n := utf8.RuneCountInString(linha); n > maior {
			maior = n
		}
	}
	return maior
}

// contar escreve uma quantidade com o substantivo no singular ou no plural:
// "1 caractere", "3 caracteres".
func contar(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, plural)
}
