// Editor de texto com Desfazer e Refazer, feito sobre duas pilhas (LIFO)
// implementadas à mão com nós e ponteiros. Trabalho Final de Estrutura de
// Dados 1.
//
// Este arquivo só liga a interface de terminal ao teclado e à tela. Veja o
// README.md para a organização do projeto e as instruções de execução.
package main

import (
	"os"

	"github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA/trabalho-final-pilha-editor-undo-redo/cli"
)

// main roda a interface lendo do teclado e escrevendo na tela.
func main() {
	cli.Executar(os.Stdin, os.Stdout)
}
