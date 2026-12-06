// Package cli é a camada de interface com o usuário: um menu no terminal que
// lê comandos, valida as entradas, chama o pacote editor e mostra, depois de
// cada operação, o texto e o estado das duas pilhas.
//
// Executar recebe o leitor e o escritor como parâmetros (em vez de usar
// direto o teclado e a tela), o que permite testar o programa inteiro com
// entradas simuladas.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA/trabalho-final-pilha-editor-undo-redo/editor"
)

const (
	// limiteLinha é o máximo de bytes guardados de uma linha digitada. O que
	// passar disso é descartado (e o editor recusa o texto por ser longo
	// demais), para uma linha gigante não consumir a memória.
	limiteLinha = 8192

	// limiteCitacao é o máximo de caracteres de uma entrada repetida numa
	// mensagem de erro.
	limiteCitacao = 30

	// passosDemo é a quantidade de passos da demonstração guiada.
	passosDemo = 8
)

const banner = `==================================================================
  EDITOR DE TEXTO COM DESFAZER / REFAZER  -  Pilha (LIFO)
  Trabalho Final de Estrutura de Dados 1
==================================================================
`

const menu = `==================== MENU ====================
 1) Inserir texto         (Push em DESFAZER)
 2) Apagar trecho         (Push em DESFAZER)
 3) Desfazer              (Pop de DESFAZER, Push em REFAZER)
 4) Refazer               (Pop de REFAZER, Push em DESFAZER)
 5) Consultar topos       (Peek e IsEmpty das duas pilhas)
 6) Ver estado atual
 7) Demonstração guiada
 8) Reiniciar o editor
 9) Alternar layout das pilhas
 0) Sair
==============================================
`

// sessao guarda o que o programa precisa durante a execução.
type sessao struct {
	entrada     *bufio.Reader
	saida       io.Writer
	ed          *editor.Editor
	vertical    bool // layout das pilhas: uma sobre a outra, em vez de lado a lado
	sair        bool // o usuário escolheu a opção 0
	eof         bool // a entrada acabou (Ctrl+D / Ctrl+Z ou fim do arquivo); a última linha já foi lida
	semResposta bool // uma pergunta ficou sem resposta porque a entrada tinha acabado
}

// Executar roda o programa: mostra o menu, lê as opções de entrada e escreve
// tudo em saida, até o usuário escolher "Sair" ou a entrada acabar.
func Executar(entrada io.Reader, saida io.Writer) {
	s := &sessao{
		entrada: bufio.NewReader(entrada),
		saida:   saida,
		ed:      editor.Novo(),
	}

	s.escreva(banner)
	s.mostrarEstado()
	for !s.sair && !s.eof {
		s.escreva("\n" + menu)
		linha, ok := s.lerLinha("Escolha uma opção: ")
		if !ok {
			break
		}
		s.executarOpcao(strings.TrimSpace(linha))
	}

	if s.sair {
		s.escreva("Até logo!\n")
	} else {
		s.escreva("\nEntrada encerrada. Até logo!\n")
	}
}

// executarOpcao despacha a opção digitada no menu.
func (s *sessao) executarOpcao(opcao string) {
	switch opcao {
	case "1":
		s.menuInserir()
	case "2":
		s.menuApagar()
	case "3":
		s.desfazer()
	case "4":
		s.refazer()
	case "5":
		s.consultarTopos()
	case "6":
		s.mostrarEstado()
	case "7":
		s.demonstracao()
	case "8":
		s.reiniciar()
	case "9":
		s.alternarLayout()
	case "0":
		s.sair = true
	case "":
		s.erro("digite o número de uma opção do menu")
	default:
		s.erro(fmt.Sprintf("opção inválida %s. Digite um número de 0 a 9", citar(opcao)))
	}
}

// ---------- operações do menu ----------

// menuInserir pergunta o texto e a posição e insere.
func (s *sessao) menuInserir() {
	texto, ok := s.lerLinha(fmt.Sprintf("Texto a inserir (até %d caracteres): ", editor.LimiteTextoPorAcao))
	if !ok {
		return
	}
	// O texto é validado antes de pedir a posição: não adianta o usuário
	// escolher onde inserir algo que o editor vai recusar.
	if err := editor.ValidarTexto(texto); err != nil {
		s.erro(err.Error())
		s.concluir()
		return
	}

	fim := s.ed.Tamanho()
	posicao, ok := s.lerInteiro(fmt.Sprintf("Posição de 0 a %d (Enter = no fim): ", fim), fim)
	if !ok {
		s.concluir()
		return
	}
	s.inserir(posicao, texto)
}

// menuApagar pergunta quantos caracteres apagar e a partir de onde.
func (s *sessao) menuApagar() {
	total := s.ed.Tamanho()
	if total == 0 {
		s.erro(editor.ErrEditorVazio.Error())
		s.concluir()
		return
	}

	quantidade, ok := s.lerInteiro("Quantos caracteres apagar? (Enter = 1): ", 1)
	if !ok {
		s.concluir()
		return
	}

	// Padrão da posição: apagar os últimos 'quantidade' caracteres.
	padrao := total - quantidade
	if padrao < 0 {
		padrao = 0
	}
	if padrao > total-1 {
		padrao = total - 1
	}
	posicao, ok := s.lerInteiro(fmt.Sprintf("Posição inicial, de 0 a %d (Enter = %d): ", total-1, padrao), padrao)
	if !ok {
		s.concluir()
		return
	}
	s.apagar(posicao, quantidade)
}

// inserir executa uma inserção e mostra o resultado e o estado das pilhas.
func (s *sessao) inserir(posicao int, texto string) {
	refazerAntes := s.ed.QtdRefazer()
	if err := s.ed.Inserir(posicao, texto); err != nil {
		s.erro(err.Error())
		s.concluir()
		return
	}
	s.ok(fmt.Sprintf("texto inserido na posição %d", posicao))
	s.notaPush()
	s.notaRefazerEsvaziada(refazerAntes)
	s.concluir()
}

// apagar executa uma remoção e mostra o resultado e o estado das pilhas.
func (s *sessao) apagar(posicao, quantidade int) {
	refazerAntes := s.ed.QtdRefazer()
	if _, err := s.ed.Apagar(posicao, quantidade); err != nil {
		s.erro(err.Error())
		s.concluir()
		return
	}
	s.ok(fmt.Sprintf("trecho apagado (%s, a partir da posição %d)", contar(quantidade, "caractere", "caracteres"), posicao))
	s.notaPush()
	s.notaRefazerEsvaziada(refazerAntes)
	s.concluir()
}

// desfazer faz Pop em DESFAZER e Push em REFAZER (dentro do editor) e conta
// ao usuário o que aconteceu.
func (s *sessao) desfazer() {
	acao, err := s.ed.Desfazer()
	switch {
	case errors.Is(err, editor.ErrNadaParaDesfazer):
		s.erro(err.Error())
		s.nota("A pilha DESFAZER está vazia (IsEmpty = sim); nada foi alterado.")
	case err != nil:
		s.erro(err.Error())
	default:
		s.ok(fmt.Sprintf("ação desfeita: %s", acao))
		s.nota("Pop em DESFAZER, efeito revertido, Push em REFAZER.")
	}
	s.concluir()
}

// refazer faz Pop em REFAZER e Push em DESFAZER (dentro do editor) e conta
// ao usuário o que aconteceu.
func (s *sessao) refazer() {
	acao, err := s.ed.Refazer()
	switch {
	case errors.Is(err, editor.ErrNadaParaRefazer):
		s.erro(err.Error())
		s.nota("A pilha REFAZER está vazia (IsEmpty = sim); nada foi alterado.")
	case err != nil:
		s.erro(err.Error())
	default:
		s.ok(fmt.Sprintf("ação refeita: %s", acao))
		s.nota("Pop em REFAZER, efeito reaplicado, Push em DESFAZER.")
	}
	s.concluir()
}

// consultarTopos mostra o IsEmpty e o Peek das duas pilhas, sem remover nada.
func (s *sessao) consultarTopos() {
	semAcao := "(nada: pilha vazia)"
	s.escreva("Consulta às pilhas (somente leitura, nada é removido):\n")
	s.escreva(fmt.Sprintf("  DESFAZER  IsEmpty: %s | Peek: %s\n", simNao(s.ed.DesfazerVazia()), descreverTopo(s.ed.TopoDesfazer, semAcao)))
	s.escreva(fmt.Sprintf("  REFAZER   IsEmpty: %s | Peek: %s\n", simNao(s.ed.RefazerVazia()), descreverTopo(s.ed.TopoRefazer, semAcao)))
}

// reiniciar apaga o texto e esvazia as duas pilhas, depois de confirmar.
func (s *sessao) reiniciar() {
	resposta, ok := s.confirmar("Isto apaga o texto e esvazia as duas pilhas. Confirmar? (s/n): ")
	if !ok {
		return
	}
	switch resposta {
	case respostaSim:
		s.ed.Reiniciar()
		s.ok("editor reiniciado (texto vazio e pilhas vazias)")
		s.concluir()
	case respostaNao:
		s.escreva("Reinício cancelado.\n")
		s.concluir()
	default: // resposta inválida: o erro já foi mostrado por confirmar
		s.concluir()
	}
}

// alternarLayout troca entre pilhas lado a lado e pilhas uma sobre a outra.
func (s *sessao) alternarLayout() {
	s.vertical = !s.vertical
	if s.vertical {
		s.escreva("Layout das pilhas: vertical.\n")
	} else {
		s.escreva("Layout das pilhas: lado a lado.\n")
	}
	s.concluir()
}

// ---------- demonstração guiada ----------

// demonstracao executa, passo a passo, o exemplo explicado no vídeo. Antes de
// cada passo explica o que vai acontecer e espera o Enter.
func (s *sessao) demonstracao() {
	if s.ed.Tamanho() > 0 || !s.ed.DesfazerVazia() || !s.ed.RefazerVazia() {
		resposta, ok := s.confirmar("A demonstração reinicia o editor (texto e pilhas). Continuar? (s/n): ")
		if !ok {
			return
		}
		switch resposta {
		case respostaNao:
			s.escreva("Demonstração cancelada.\n")
			s.concluir()
			return
		case respostaInvalida:
			s.concluir()
			return
		}
	}

	s.ed.Reiniciar()
	s.escreva(linhaDivisoria)
	s.escreva("DEMONSTRAÇÃO GUIADA: o exemplo \"Olá\", \" mundo\", \"!\"\n")
	s.escreva("Em cada passo, leia o que vai acontecer e pressione Enter.\n")
	s.escreva(linhaDivisoria)

	for passo := 1; passo <= passosDemo; passo++ {
		s.escreva(fmt.Sprintf("\nPasso %d/%d: %s\n", passo, passosDemo, descricaoDoPasso(passo)))
		if _, ok := s.lerLinha("Pressione Enter para executar este passo..."); !ok {
			return
		}
		s.executarPasso(passo)
	}
	s.escreva("\nFim da demonstração. O editor continua com este estado (opção 8 para reiniciar).\n")
}

// descricaoDoPasso diz o que o passo da demonstração vai fazer.
func descricaoDoPasso(passo int) string {
	switch passo {
	case 1:
		return `Inserir "Olá" no começo do texto (Push em DESFAZER).`
	case 2:
		return `Inserir " mundo" no fim do texto (Push em DESFAZER).`
	case 3:
		return `Inserir "!" no fim do texto (Push em DESFAZER): o topo de DESFAZER passa a ser "!".`
	case 4:
		return `Desfazer: Pop em DESFAZER tira o "!" e Push em REFAZER o guarda.`
	case 5:
		return `Desfazer de novo: sai " mundo" e vai para cima do "!" em REFAZER.`
	case 6:
		return `Refazer: Pop em REFAZER devolve primeiro " mundo", o último que foi desfeito (LIFO).`
	case 7:
		return `Ação nova (inserir "?"): a pilha REFAZER é esvaziada, porque aquele futuro deixou de existir.`
	default:
		return `Refazer com a pilha REFAZER vazia: o erro é tratado e o programa não trava.`
	}
}

// executarPasso faz o que a descrição do passo anunciou.
func (s *sessao) executarPasso(passo int) {
	switch passo {
	case 1:
		s.inserir(0, "Olá")
	case 2:
		s.inserir(3, " mundo")
	case 3:
		s.inserir(9, "!")
	case 4, 5:
		s.desfazer()
	case 6:
		s.refazer()
	case 7:
		s.inserir(9, "?")
	default:
		s.refazer()
	}
}

// ---------- leitura da entrada ----------

// lerLinha mostra o prompt e lê uma linha (sem o \n nem o \r do Windows). O
// espaço do começo e do fim é preservado, pois faz parte do texto digitado.
// Devolve ok=false se a entrada já tinha acabado. Se a última linha vier sem
// \n, ela é devolvida normalmente e a entrada passa a contar como encerrada.
func (s *sessao) lerLinha(prompt string) (linha string, ok bool) {
	if s.eof {
		s.semResposta = true
		return "", false
	}
	s.escreva(prompt)

	var lida strings.Builder
	leuAlgo := false
	for {
		caractere, tamanho, err := s.entrada.ReadRune()
		if err != nil { // fim da entrada; um erro de leitura é tratado do mesmo jeito
			s.eof = true
			break
		}
		leuAlgo = true
		if caractere == '\n' {
			break
		}
		if lida.Len() >= limiteLinha { // além do limite, descarta até o fim da linha
			continue
		}
		if caractere == utf8.RuneError && tamanho == 1 {
			// Byte que não é UTF-8 válido: guarda o byte original, e não o "�"
			// que o ReadRune devolve no lugar dele, para o editor poder recusá-lo.
			_ = s.entrada.UnreadRune()
			original, _ := s.entrada.ReadByte()
			lida.WriteByte(original)
			continue
		}
		lida.WriteRune(caractere)
	}

	if s.eof && !leuAlgo {
		s.semResposta = true
		return "", false
	}
	return strings.TrimSuffix(lida.String(), "\r"), true
}

// lerInteiro lê um número inteiro. Enter sozinho devolve o padrão. Se o texto
// não for um inteiro válido, mostra o erro e devolve ok=false (a operação é
// cancelada); ok=false também quando a entrada acabou.
func (s *sessao) lerInteiro(prompt string, padrao int) (valor int, ok bool) {
	linha, ok := s.lerLinha(prompt)
	if !ok {
		return 0, false
	}
	texto := strings.TrimSpace(linha)
	if texto == "" {
		return padrao, true
	}
	valor, err := strconv.Atoi(texto)
	if err != nil {
		s.erro(fmt.Sprintf("%s não é um número inteiro", citar(texto)))
		return 0, false
	}
	return valor, true
}

type resposta int

const (
	respostaSim resposta = iota
	respostaNao
	respostaInvalida
)

// confirmar faz uma pergunta de sim ou não. Uma resposta fora de s/sim/n/não
// mostra o erro e vale como "inválida" (quem chamou cancela a operação).
// ok=false quando a entrada acabou.
func (s *sessao) confirmar(prompt string) (r resposta, ok bool) {
	linha, ok := s.lerLinha(prompt)
	if !ok {
		return respostaInvalida, false
	}
	switch strings.ToLower(strings.TrimSpace(linha)) {
	case "s", "sim":
		return respostaSim, true
	case "n", "nao", "não":
		return respostaNao, true
	}
	s.erro(fmt.Sprintf("resposta inválida %s. Operação cancelada", citar(linha)))
	return respostaInvalida, true
}

// ---------- mensagens ----------

// escreva manda o texto para a saída (a tela, no programa real).
func (s *sessao) escreva(texto string) {
	_, _ = io.WriteString(s.saida, texto)
}

// ok escreve uma confirmação.
func (s *sessao) ok(mensagem string) {
	s.escreva("OK: " + mensagem + ".\n")
}

// erro escreve uma mensagem de erro.
func (s *sessao) erro(mensagem string) {
	s.escreva("ERRO: " + mensagem + ".\n")
}

// nota escreve uma linha de detalhe, recuada, logo abaixo de OK ou ERRO.
func (s *sessao) nota(mensagem string) {
	s.escreva("    " + mensagem + "\n")
}

// notaPush conta que a ação mais recente foi empilhada em DESFAZER.
func (s *sessao) notaPush() {
	if topo, err := s.ed.TopoDesfazer(); err == nil {
		s.nota(fmt.Sprintf("Push: a ação %s foi empilhada em DESFAZER.", topo))
	}
}

// notaRefazerEsvaziada avisa quando uma ação nova descartou ações que
// estavam na pilha REFAZER.
func (s *sessao) notaRefazerEsvaziada(refazerAntes int) {
	if refazerAntes == 0 {
		return
	}
	if refazerAntes == 1 {
		s.nota("A pilha REFAZER foi esvaziada: 1 ação desfeita não pode mais ser refeita.")
		return
	}
	s.nota(fmt.Sprintf("A pilha REFAZER foi esvaziada: %d ações desfeitas não podem mais ser refeitas.", refazerAntes))
}

// mostrarEstado desenha o texto e as duas pilhas.
func (s *sessao) mostrarEstado() {
	s.escreva(painelEstado(s.ed, s.vertical))
}

// concluir fecha uma operação mostrando o estado, a não ser que ela tenha sido
// interrompida porque a entrada acabou (não há mais ninguém para ler).
func (s *sessao) concluir() {
	if !s.semResposta {
		s.mostrarEstado()
	}
}

// citar devolve a entrada entre aspas para repeti-la numa mensagem. Uma
// entrada enorme é cortada em limiteCitacao caracteres, para não inundar a
// tela, e a mensagem diz quantos ficaram de fora: "abc..." (+70 caracteres).
func citar(texto string) string {
	n, corte := 0, len(texto)
	for i := range texto {
		if n == limiteCitacao {
			corte = i
		}
		n++
	}
	if n <= limiteCitacao {
		return strconv.Quote(texto)
	}
	return fmt.Sprintf("%s (+%s)", strconv.Quote(texto[:corte]), contar(n-limiteCitacao, "caractere", "caracteres"))
}

// simNao escreve um valor lógico como "sim" ou "não".
func simNao(valor bool) string {
	if valor {
		return "sim"
	}
	return "não"
}
