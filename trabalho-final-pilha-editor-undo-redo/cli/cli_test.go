package cli

import (
	"bytes"
	"io"
	"math/rand"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Cada teste diz, no comentário, qual defeito de implementação ele pegaria.
// Os testes rodam o programa inteiro (Executar) com entradas simuladas e
// conferem o que o usuário veria no terminal.

// ---------- apoio ----------

// rodar executa a interface com a entrada dada e devolve tudo que ela imprimiu.
// Falha se o programa entrar em pânico ou não terminar (laço infinito).
func rodar(t *testing.T, entrada string) string {
	t.Helper()
	var saida bytes.Buffer
	terminou := make(chan interface{}, 1)

	go func() {
		defer func() { terminou <- recover() }()
		Executar(strings.NewReader(entrada), &saida)
	}()

	select {
	case pânico := <-terminou:
		if pânico != nil {
			t.Fatalf("Executar entrou em pânico: %v\nentrada: %q", pânico, resumoDaEntrada(entrada))
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("Executar não terminou em 10s (laço infinito?)\nentrada: %q", resumoDaEntrada(entrada))
	}
	return saida.String()
}

func resumoDaEntrada(entrada string) string {
	if len(entrada) > 300 {
		return entrada[:300] + "..."
	}
	return entrada
}

func esperarContem(t *testing.T, saida string, trechos ...string) {
	t.Helper()
	faltando := false
	for _, trecho := range trechos {
		if !strings.Contains(saida, trecho) {
			t.Errorf("a saída deveria conter %q", trecho)
			faltando = true
		}
	}
	if faltando {
		t.Logf("--- saída completa ---\n%s", saida)
	}
}

func esperarNaoContem(t *testing.T, saida string, trechos ...string) {
	t.Helper()
	for _, trecho := range trechos {
		if strings.Contains(saida, trecho) {
			t.Errorf("a saída NÃO deveria conter %q", trecho)
			t.Logf("--- saída completa ---\n%s", saida)
			return
		}
	}
}

// ---------- menu ----------

// Defeito pego: menu sem as opções (o usuário não saberia o que digitar) ou
// opção 0 que não encerra.
func TestMenuApareceEOpcaoZeroEncerra(t *testing.T) {
	saida := rodar(t, "0\n")

	esperarContem(t, saida,
		"EDITOR DE TEXTO COM DESFAZER / REFAZER",
		"1) Inserir texto", "2) Apagar trecho", "3) Desfazer", "4) Refazer",
		"5) Consultar topos", "6) Ver estado atual", "7) Demonstração guiada",
		"8) Reiniciar o editor", "9) Alternar layout das pilhas", "0) Sair",
		"Escolha uma opção: ",
		"Até logo!",
	)
}

// Defeito pego: opção 0 que não sai de verdade (o programa seguiria lendo a
// entrada até ela acabar) ou que é perdida quando é a última linha sem Enter.
func TestOpcaoZeroEncerraNaHoraEIgnoraORestoDaEntrada(t *testing.T) {
	casos := []struct {
		nome, entrada string
		inseriu       bool // o "abc" digitado antes do 0 deve ter sido inserido
	}{
		{"com Enter e entrada sobrando depois", "0\n1\nabc\n\n", false},
		{"última linha sem Enter", "1\nabc\n\n0", true},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := rodar(t, c.entrada)

			if !strings.HasSuffix(saida, "Escolha uma opção: Até logo!\n") {
				t.Fatalf("deveria terminar logo depois do 0, com \"Até logo!\".\n%s", saida)
			}
			esperarNaoContem(t, saida, "Entrada encerrada")
			if inseriu := strings.Contains(saida, "|abc|"); inseriu != c.inseriu {
				t.Fatalf("\"abc\" inserido = %t, esperado %t.\n%s", inseriu, c.inseriu, saida)
			}
		})
	}
}

// Defeito pego: não mostrar o estado vazio logo de início (o espectador do
// vídeo não veria as duas pilhas vazias antes da primeira operação).
func TestEstadoInicialMostraTextoVazioEDuasPilhasVazias(t *testing.T) {
	saida := rodar(t, "0\n")

	esperarContem(t, saida,
		"TEXTO (0 caracteres):", "(texto vazio)",
		"PILHA DESFAZER (0)", "PILHA REFAZER (0)", "(pilha vazia)",
		"Próxima a desfazer (Peek): nenhuma (pilha vazia)",
		"Próxima a refazer  (Peek): nenhuma (pilha vazia)",
	)
}

// Defeito pego: opção inválida derrubar o programa, ser aceita em silêncio ou
// não explicar o que digitar.
func TestOpcaoDeMenuInvalidaMostraErroEContinua(t *testing.T) {
	saida := rodar(t, "x\n42\n\n-1\n0\n")

	esperarContem(t, saida,
		`ERRO: opção inválida "x". Digite um número de 0 a 9.`,
		`ERRO: opção inválida "42". Digite um número de 0 a 9.`,
		`ERRO: opção inválida "-1". Digite um número de 0 a 9.`,
		"ERRO: digite o número de uma opção do menu.",
		"Até logo!",
	)
}

// Defeito pego: repetir uma entrada enorme inteira na mensagem de erro (a
// tela seria inundada). A citação para em 30 caracteres e diz quantos faltaram.
func TestOpcaoInvalidaLongaEhCitadaPelaMetade(t *testing.T) {
	saida := rodar(t, strings.Repeat("á", 100)+"\n0\n")

	esperarContem(t, saida, `ERRO: opção inválida "`+strings.Repeat("á", 30)+`" (+70 caracteres). Digite um número de 0 a 9.`)
	esperarNaoContem(t, saida, strings.Repeat("á", 31))
}

// Defeito pego: o último comando, digitado sem Enter (arquivo de entrada sem
// a quebra de linha final), ser executado sem mostrar o estado depois.
func TestComandoNaUltimaLinhaSemEnterMostraOEstado(t *testing.T) {
	saida := rodar(t, "1\nabc\n\n3") // desfazer, sem Enter no fim

	ultimo := saida[strings.LastIndex(saida, "Escolha uma opção: "):]
	esperarContem(t, ultimo,
		`OK: ação desfeita: Inserir "abc" @0.`,
		"TEXTO (0 caracteres):",
		"PILHA DESFAZER (0)  |  PILHA REFAZER (1)",
		"Entrada encerrada. Até logo!",
	)
}

// ---------- inserir ----------

// Defeito pego: o usuário não ver a confirmação, o texto ou o Push na pilha
// (o vídeo precisa mostrar a operação acontecendo na estrutura).
func TestInserirNoFimMostraConfirmacaoTextoEPilhas(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n0\n") // Enter na posição = no fim

	esperarContem(t, saida,
		"OK: texto inserido na posição 0.",
		`Push: a ação Inserir "Olá" @0 foi empilhada em DESFAZER.`,
		"TEXTO (3 caracteres):", "|Olá|",
		`[1] Inserir "Olá" @0  <- topo e base`,
		"(pilha vazia)", // a pilha Refazer continua vazia
		`Próxima a desfazer (Peek): Inserir "Olá" @0`,
	)
}

// Defeito pego: posição informada ignorada (sempre inserindo no fim).
func TestInserirNoMeioUsaAPosicaoInformada(t *testing.T) {
	saida := rodar(t, "1\nOlá!\n\n1\n mundo\n3\n0\n")

	esperarContem(t, saida,
		"OK: texto inserido na posição 3.",
		"|Olá mundo!|",
		`Inserir " mundo" @3`,
	)
}

// Defeito pego: a interface não avisar que uma ação nova descarta o "futuro"
// desfeito (regra central do Undo/Redo).
func TestAcaoNovaAvisaQueRefazerFoiEsvaziada(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\n!\n\n3\n1\n?\n\n0\n")

	esperarContem(t, saida,
		"A pilha REFAZER foi esvaziada: 1 ação desfeita não pode mais ser refeita.",
		"|Olá?|",
	)
}

// Defeito pego: o aviso contar errado quantas ações foram descartadas.
func TestAvisoDeRefazerEsvaziadaContaAsAcoesDescartadas(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\n!\n\n3\n3\n1\n?\n\n0\n") // desfaz duas, depois ação nova

	esperarContem(t, saida,
		"A pilha REFAZER foi esvaziada: 2 ações desfeitas não podem mais ser refeitas.",
		"|?|",
	)
}

// Defeito pego: pedir a posição antes de validar o texto (o usuário digitaria
// a posição à toa) ou aceitar texto vazio/inválido.
func TestTextoInvalidoEhRecusadoAntesDePedirAPosicao(t *testing.T) {
	casos := []struct {
		nome    string
		entrada string
		erro    string
	}{
		{"vazio", "1\n\n0\n", "ERRO: o texto não pode ser vazio."},
		{"com tabulação", "1\na\tb\n0\n",
			"ERRO: o texto tem caracteres inválidos: tabulação, escape e outros caracteres de controle não são aceitos."},
		{"com ESC do terminal", "1\n\x1b[31mx\n0\n", "ERRO: o texto tem caracteres inválidos"},
		// "Olá" salvo em Latin-1 (á = byte 0xE1): não pode virar "Ol�" no texto
		{"bytes fora do UTF-8", "1\nOl\xe1\n0\n",
			"ERRO: o texto tem caracteres inválidos: não está em UTF-8 (se veio de um arquivo, salve-o como UTF-8)."},
		{"longo demais", "1\n" + strings.Repeat("a", 1001) + "\n0\n", "ERRO: texto longo demais: no máximo 1000 caracteres por ação."},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := rodar(t, c.entrada)

			esperarContem(t, saida, c.erro, "TEXTO (0 caracteres):")
			esperarNaoContem(t, saida, "Posição de 0 a", "OK: texto inserido")
		})
	}
}

// Defeito pego: número inválido derrubar o programa (Atoi sem tratar o erro),
// ou alterar o texto mesmo assim.
func TestNumeroInvalidoCancelaAOperacaoSemMudarNada(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\nX\nabc\n6\n0\n")

	esperarContem(t, saida, `ERRO: "abc" não é um número inteiro.`, "|Olá|")
	esperarNaoContem(t, saida, "|OláX|", "|XOlá|")
}

// Defeito pego: número gigante estourar a conversão sem tratamento.
func TestNumeroGiganteEhRecusadoComoInvalido(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\nX\n99999999999999999999\n0\n")

	esperarContem(t, saida, `ERRO: "99999999999999999999" não é um número inteiro.`)
}

// Defeito pego: posição fora do texto aceita, ou erro sem dizer quais valores
// valem.
func TestPosicaoForaDoTextoMostraAFaixaValida(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\nX\n9\n1\nY\n-1\n0\n")

	esperarContem(t, saida, "ERRO: posição fora do texto: use de 0 a 3.", "|Olá|")
	esperarNaoContem(t, saida, "|OláX|", "|YOlá|")
}

// ---------- apagar ----------

// Defeito pego: apagar o trecho errado ou não mostrar a ação empilhada.
func TestApagarPorQuantidadeEPosicao(t *testing.T) {
	saida := rodar(t, "1\nOlá mundo!\n\n2\n3\n5\n0\n")

	esperarContem(t, saida,
		"OK: trecho apagado (3 caracteres, a partir da posição 5).",
		`Push: a ação Apagar "und" @5 foi empilhada em DESFAZER.`,
		"|Olá mo!|",
	)
}

// Defeito pego: Enter não aplicar os padrões (1 caractere, no fim do texto).
func TestApagarComEnterApagaOUltimoCaractere(t *testing.T) {
	saida := rodar(t, "1\nabc\n\n2\n\n\n0\n")

	esperarContem(t, saida,
		"OK: trecho apagado (1 caractere, a partir da posição 2).",
		`Apagar "c" @2`,
		"|ab|",
	)
}

// Defeito pego: pedir quantidade e posição quando não há nada para apagar, ou
// derrubar o programa com texto vazio.
func TestApagarComTextoVazioAvisaSemPedirDados(t *testing.T) {
	saida := rodar(t, "2\n0\n")

	esperarContem(t, saida, "ERRO: o texto está vazio: não há o que apagar.")
	esperarNaoContem(t, saida, "Quantos caracteres apagar?")
}

// Defeito pego: intervalo que passa do fim aceito, ou sem a explicação.
func TestApagarAlemDoFimMostraErroENaoMudaOTexto(t *testing.T) {
	saida := rodar(t, "1\nabc\n\n2\n5\n1\n0\n")

	esperarContem(t, saida, "ERRO: o trecho passa do fim do texto: a partir da posição 1 restam só 2 caracteres.", "|abc|")
}

// ---------- desfazer e refazer ----------

// Defeito pego: o vídeo precisa deixar claro o Pop e o Push que cada comando
// faz; também confere que o texto volta e vai.
func TestDesfazerERefazerPeloMenuMostramPopEPush(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n1\n mundo\n\n3\n4\n0\n")

	esperarContem(t, saida,
		`OK: ação desfeita: Inserir " mundo" @3.`,
		"Pop em DESFAZER, efeito revertido, Push em REFAZER.",
		`OK: ação refeita: Inserir " mundo" @3.`,
		"Pop em REFAZER, efeito reaplicado, Push em DESFAZER.",
		"|Olá mundo|",
	)
}

// Defeito pego: Desfazer/Refazer com pilha vazia derrubar o programa ou não
// avisar o usuário. É o requisito de tratamento defensivo do enunciado.
func TestDesfazerERefazerSemAcoesMostramErroEOProgramaContinua(t *testing.T) {
	saida := rodar(t, "3\n4\n6\n0\n")

	esperarContem(t, saida,
		"ERRO: não há nenhuma ação para desfazer.",
		"A pilha DESFAZER está vazia (IsEmpty = sim); nada foi alterado.",
		"ERRO: não há nenhuma ação para refazer.",
		"A pilha REFAZER está vazia (IsEmpty = sim); nada foi alterado.",
		"Até logo!", // o programa seguiu funcionando até o fim
	)
	if n := strings.Count(saida, "ERRO:"); n != 2 {
		t.Fatalf("esperados exatamente 2 erros, houve %d", n)
	}
}

// ---------- Peek e IsEmpty ----------

// Defeito pego: consulta que remove elementos, que olha a pilha errada ou que
// não mostra o IsEmpty.
func TestConsultarToposMostraIsEmptyEPeekSemRemover(t *testing.T) {
	saida := rodar(t, "5\n1\nOlá\n\n5\n1\n!\n\n3\n5\n6\n0\n")

	esperarContem(t, saida,
		// 1ª consulta: tudo vazio
		"DESFAZER  IsEmpty: sim | Peek: (nada: pilha vazia)",
		"REFAZER   IsEmpty: sim | Peek: (nada: pilha vazia)",
		// 2ª consulta: só DESFAZER tem ação (pega a troca de uma pilha pela outra)
		"  DESFAZER  IsEmpty: não | Peek: Inserir \"Olá\" @0\n"+
			"  REFAZER   IsEmpty: sim | Peek: (nada: pilha vazia)\n",
		// 3ª consulta: depois de inserir "!" e desfazer o "!"
		`DESFAZER  IsEmpty: não | Peek: Inserir "Olá" @0`,
		`REFAZER   IsEmpty: não | Peek: Inserir "!" @3`,
	)
	// o estado depois das consultas continua com as duas pilhas intactas
	esperarContem(t, saida, `[1] Inserir "Olá" @0  <- topo e base`, `[1] Inserir "!" @3  <- topo e base`)
}

// ---------- demonstração guiada ----------

// Este é o exemplo explicado no vídeo (partes 1 e 2). Defeito pego: passos
// fora de ordem, LIFO errado, ou a regra "ação nova esvazia Refazer" ausente.
func TestDemonstracaoGuiadaPercorreOExemploDoVideo(t *testing.T) {
	saida := rodar(t, "7\n"+strings.Repeat("\n", 8)+"0\n") // 8 Enters, um por passo

	esperarContem(t, saida,
		"DEMONSTRAÇÃO GUIADA",
		"Passo 1/8", "Passo 2/8", "Passo 3/8", "Passo 4/8",
		"Passo 5/8", "Passo 6/8", "Passo 7/8", "Passo 8/8",
		"Pressione Enter para executar este passo...",
		// passo 3: três inserções empilhadas, "!" no topo
		`[3] Inserir "!" @9  <- topo`,
		// passos 4 e 5: "!" e depois " mundo" vão para Refazer, nessa ordem (" mundo" fica por cima)
		`[2] Inserir " mundo" @3  <- topo`,
		`[1] Inserir "!" @9  <- base`,
		// passo 6: volta primeiro " mundo"
		`OK: ação refeita: Inserir " mundo" @3.`,
		// passo 7: ação nova esvazia Refazer
		"A pilha REFAZER foi esvaziada: 1 ação desfeita não pode mais ser refeita.",
		"|Olá mundo?|",
		// passo 8: erro tratado
		"ERRO: não há nenhuma ação para refazer.",
		"Fim da demonstração.",
		"Até logo!",
	)
	esperarNaoContem(t, saida, "Passo 9/8")
}

// Defeito pego: a demonstração apagar o trabalho do usuário sem avisar.
func TestDemonstracaoPedeConfirmacaoQuandoHaConteudo(t *testing.T) {
	saida := rodar(t, "1\nabc\n\n7\nn\n6\n0\n")

	esperarContem(t, saida,
		"A demonstração reinicia o editor (texto e pilhas). Continuar? (s/n): ",
		"Demonstração cancelada.",
		"|abc|",
	)
	esperarNaoContem(t, saida, "Passo 1/8")
}

// ---------- reiniciar e layout ----------

// Defeito pego: reiniciar sem confirmação, ou confirmação que aceita
// qualquer resposta.
func TestReiniciarPedeConfirmacaoEAceitaSoRespostasValidas(t *testing.T) {
	// n: cancela e o texto continua; s: reinicia; resposta estranha: cancela com erro
	saida := rodar(t, "1\nabc\n\n8\nn\n6\n8\nquem sabe\n8\ns\n6\n0\n")

	esperarContem(t, saida,
		"Isto apaga o texto e esvazia as duas pilhas. Confirmar? (s/n): ",
		"Reinício cancelado.",
		`ERRO: resposta inválida "quem sabe". Operação cancelada.`,
		"OK: editor reiniciado (texto vazio e pilhas vazias).",
	)
	// depois do "s", o texto some
	final := saida[strings.LastIndex(saida, "OK: editor reiniciado"):]
	esperarContem(t, final, "TEXTO (0 caracteres):", "(texto vazio)")
	esperarNaoContem(t, final, "|abc|")
}

// Defeito pego: uma confirmação cancelada (com "n" ou com resposta inválida)
// voltar ao menu sem mostrar o estado, diferente das outras operações.
func TestConfirmacaoCanceladaMostraOEstado(t *testing.T) {
	casos := []struct {
		nome, entrada, mensagem string
	}{
		{"reiniciar com n", "1\nabc\n\n8\nn\n0\n", "Reinício cancelado."},
		{"reiniciar com resposta inválida", "1\nabc\n\n8\nquem sabe\n0\n", `ERRO: resposta inválida "quem sabe"`},
		{"demonstração com n", "1\nabc\n\n7\nn\n0\n", "Demonstração cancelada."},
		{"demonstração com resposta inválida", "1\nabc\n\n7\nquem sabe\n0\n", `ERRO: resposta inválida "quem sabe"`},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := rodar(t, c.entrada)

			i := strings.Index(saida, c.mensagem)
			if i < 0 {
				t.Fatalf("mensagem %q não apareceu.\n%s", c.mensagem, saida)
			}
			depois := saida[i:]
			depois = depois[:strings.Index(depois, "Escolha uma opção:")]
			esperarContem(t, depois, "|abc|", "PILHA DESFAZER (1)", "PILHA REFAZER (0)")
		})
	}
}

// Defeito pego: opção 9 que não alterna, ou layout vertical que ainda usa
// colunas.
func TestAlternarLayoutDasPilhas(t *testing.T) {
	saida := rodar(t, "1\nOlá\n\n9\n9\n0\n")

	esperarContem(t, saida, "Layout das pilhas: vertical.", "Layout das pilhas: lado a lado.")

	depoisVertical := saida[strings.Index(saida, "Layout das pilhas: vertical."):]
	depoisVertical = depoisVertical[:strings.Index(depoisVertical, "Layout das pilhas: lado a lado.")]
	esperarContem(t, depoisVertical, "PILHA DESFAZER (1)", "PILHA REFAZER (0)")
	esperarNaoContem(t, depoisVertical, "  |  PILHA REFAZER")

	antes := saida[:strings.Index(saida, "Layout das pilhas: vertical.")]
	esperarContem(t, antes, "  |  PILHA REFAZER") // padrão: lado a lado
}

// ---------- robustez da entrada ----------

// Defeito pego: tratar o "\r" do Windows como parte do texto (o editor o
// recusaria como caractere de controle, ou o texto ficaria com lixo).
func TestFinsDeLinhaDoWindowsFuncionam(t *testing.T) {
	saida := rodar(t, "1\r\nOlá\r\n\r\n0\r\n")

	esperarContem(t, saida, "OK: texto inserido na posição 0.", "|Olá|")
	esperarNaoContem(t, saida, "ERRO:")
}

// Defeito pego: ler a linha inteira na memória sem limite (uma linha de 5 MB
// seria guardada) ou travar com ela.
func TestLinhaGiganteNaoTravaEEhRecusadaComoTextoLongo(t *testing.T) {
	saida := rodar(t, "1\n"+strings.Repeat("a", 5_000_000)+"\n0\n")

	esperarContem(t, saida, "ERRO: texto longo demais: no máximo 1000 caracteres por ação.", "TEXTO (0 caracteres):")
	if len(saida) > 100_000 {
		t.Fatalf("a saída ficou enorme (%d bytes): o texto gigante foi ecoado de volta", len(saida))
	}
}

// Defeito pego: guardar na memória a linha inteira, por maior que seja (o
// teste acima não percebe: o editor recusa o texto longo de qualquer jeito).
func TestLinhaGiganteNaoEhGuardadaInteiraNaMemoria(t *testing.T) {
	entrada := "1\n" + strings.Repeat("a", 5_000_000) + "\n0\n"
	var antes, depois runtime.MemStats

	runtime.ReadMemStats(&antes)
	Executar(strings.NewReader(entrada), io.Discard)
	runtime.ReadMemStats(&depois)

	if alocado := depois.TotalAlloc - antes.TotalAlloc; alocado > 1_000_000 {
		t.Fatalf("ler uma linha de 5 MB alocou %d bytes: a linha foi guardada inteira", alocado)
	}
}

// Defeito pego: panic ou laço infinito quando a entrada acaba no meio de uma
// pergunta (Ctrl+D / Ctrl+Z, ou arquivo de entrada incompleto).
func TestFimDaEntradaNoMeioDeUmaOperacaoEncerraSemPanico(t *testing.T) {
	casos := []struct {
		nome     string
		entrada  string
		proibido string // algo que NÃO pode ter acontecido, porque a entrada acabou antes
	}{
		{"entrada vazia", "", "OK:"},
		{"no prompt do menu, sem Enter", "1", "OK:"},
		{"no meio do texto a inserir", "1\nOl", "OK:"},
		{"depois do texto, antes da posição", "1\nOlá\n", "OK:"},
		{"no meio da confirmação", "8\n", "OK:"},
		{"no primeiro passo da demonstração", "7\n", "OK:"},
		{"no meio da demonstração", "7\n\n\n", "Passo 4/8"}, // só os passos 1 e 2 foram executados
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := rodar(t, c.entrada)

			esperarContem(t, saida, "Entrada encerrada. Até logo!")
			esperarNaoContem(t, saida, c.proibido)
		})
	}
}

// Defeito pego: continuar desenhando a tela depois que a entrada acabou (não
// há mais ninguém digitando): a despedida tem de vir logo após a pergunta.
func TestFimDaEntradaEncerraSemRedesenharATela(t *testing.T) {
	casos := []struct{ nome, entrada, fim string }{
		{"acaba na pergunta da posição", "1\nOlá\n",
			"Posição de 0 a 0 (Enter = no fim): \nEntrada encerrada. Até logo!\n"},
		{"texto na última linha, sem Enter", "1\nOlá",
			"Texto a inserir (até 1000 caracteres): \nEntrada encerrada. Até logo!\n"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida := rodar(t, c.entrada)

			if !strings.HasSuffix(saida, c.fim) {
				t.Fatalf("a saída deveria terminar com %q.\n%s", c.fim, saida)
			}
		})
	}
}

// Defeito pego: qualquer sequência de entradas ruins (números absurdos, ESC,
// NUL, linhas enormes, respostas fora do esperado, entrada cortada no meio de
// um caractere) derrubar ou travar o programa. É o requisito "nenhum comando
// pode resultar em falha abrupta". Sorteio com semente fixa.
func TestEntradasAleatoriasNaoDerrubamNemTravamOPrograma(t *testing.T) {
	sorteio := rand.New(rand.NewSource(20261207))
	fragmentos := []string{
		"1", "1", "1", "2", "2", "3", "3", "4", "4", "5", "6", "7", "8", "9",
		"", "", "", "abc", "Olá, mundo!", " espaço ", "😀", "a\tb", "\x1b[31mvermelho", "\x00",
		"-1", "0", "7", "99999999999999999999", "9223372036854775807", "-9223372036854775808", "1.5", "0x10",
		"s", "n", "sim", "não", "quem sabe",
		strings.Repeat("z", 5000), strings.Repeat("é", 1001),
	}

	for sessao := 0; sessao < 400; sessao++ {
		var entrada strings.Builder
		fim := "\n"
		if sorteio.Intn(4) == 0 {
			fim = "\r\n"
		}
		for i, n := 0, 1+sorteio.Intn(80); i < n; i++ {
			entrada.WriteString(fragmentos[sorteio.Intn(len(fragmentos))])
			entrada.WriteString(fim)
		}
		texto := entrada.String()
		if sorteio.Intn(3) == 0 { // corta a entrada num ponto qualquer, até no meio de um caractere
			texto = texto[:sorteio.Intn(len(texto)+1)]
		}

		saida := rodar(t, texto)

		esperarNaoContem(t, saida, "panic:", "goroutine ", "runtime error")
	}
}
