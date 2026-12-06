package editor

import (
	"errors"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// Cada teste diz, no comentário, qual defeito de implementação ele pegaria.

// ---------- apoio ----------

// editorDoRoteiro monta o exemplo explicado no vídeo: "Olá", " mundo", "!".
func editorDoRoteiro(t *testing.T) *Editor {
	t.Helper()
	e := Novo()
	passos := []struct {
		posicao int
		texto   string
	}{{0, "Olá"}, {3, " mundo"}, {9, "!"}}
	for _, p := range passos {
		if err := e.Inserir(p.posicao, p.texto); err != nil {
			t.Fatalf("preparação: Inserir(%d, %q) falhou: %v", p.posicao, p.texto, err)
		}
	}
	return e
}

// editorComRefazerPendente deixa o texto "Olá", com 1 ação em Desfazer e 1 em
// Refazer (a inserção de "!" foi desfeita).
func editorComRefazerPendente(t *testing.T) *Editor {
	t.Helper()
	e := Novo()
	if err := e.Inserir(0, "Olá"); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	if err := e.Inserir(3, "!"); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	return e
}

func esperarTexto(t *testing.T, e *Editor, esperado string) {
	t.Helper()
	if got := e.Texto(); got != esperado {
		t.Fatalf("Texto() = %q, esperado %q", got, esperado)
	}
}

func esperarPilhas(t *testing.T, e *Editor, desfazer, refazer int) {
	t.Helper()
	if e.QtdDesfazer() != desfazer || e.QtdRefazer() != refazer {
		t.Fatalf("pilhas Desfazer/Refazer = %d/%d, esperado %d/%d",
			e.QtdDesfazer(), e.QtdRefazer(), desfazer, refazer)
	}
}

func esperarErro(t *testing.T, err, esperado error) {
	t.Helper()
	if !errors.Is(err, esperado) {
		t.Fatalf("erro = %v, esperado %v", err, esperado)
	}
}

// ---------- estado inicial ----------

// Defeito pego: pilhas não criadas no construtor (falha ao primeiro Desfazer)
// ou estado inicial sujo.
func TestNovoEditorComecaVazio(t *testing.T) {
	e := Novo()

	esperarTexto(t, e, "")
	esperarPilhas(t, e, 0, 0)
	if !e.DesfazerVazia() || !e.RefazerVazia() {
		t.Fatal("as duas pilhas deveriam começar vazias")
	}
}

// ---------- Inserir ----------

// Defeito pego: posição contada em bytes (quebraria "á" e emoji ao meio) ou
// inserção na posição errada.
func TestInserirPosicionaPorCaractereEMantemUTF8(t *testing.T) {
	casos := []struct {
		nome     string
		inicial  string
		posicao  int
		texto    string
		esperado string
	}{
		{"em editor vazio", "", 0, "Olá", "Olá"},
		{"no fim", "Olá", 3, " mundo", "Olá mundo"},
		{"no começo", "mundo", 0, "Olá ", "Olá mundo"},
		{"depois de caractere acentuado", "Olá!", 3, " mundo", "Olá mundo!"},
		{"antes de caractere acentuado", "Olá", 2, "XY", "OlXYá"},
		{"emoji conta como um caractere", "a😀b", 2, "-", "a😀-b"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := Novo()
			if c.inicial != "" {
				if err := e.Inserir(0, c.inicial); err != nil {
					t.Fatalf("preparação: %v", err)
				}
			}

			if err := e.Inserir(c.posicao, c.texto); err != nil {
				t.Fatalf("Inserir(%d, %q) devolveu erro: %v", c.posicao, c.texto, err)
			}

			esperarTexto(t, e, c.esperado)
		})
	}
}

// Defeito pego: entrada inválida aceita, panic em vez de erro, ou uma ação
// inválida que mexe no texto ou nas pilhas (inclusive esvaziando Refazer, que
// só deve acontecer numa ação nova e válida).
func TestInserirInvalidoDevolveErroENaoMudaNada(t *testing.T) {
	casos := []struct {
		nome    string
		posicao int
		texto   string
		erro    error
	}{
		{"posição negativa", -1, "x", ErrPosicaoInvalida},
		{"posição depois do fim", 4, "x", ErrPosicaoInvalida},
		{"posição enorme", math.MaxInt, "x", ErrPosicaoInvalida},
		{"texto vazio", 0, "", ErrTextoVazio},
		{"tabulação", 0, "a\tb", ErrTextoInvalido},
		{"quebra de linha", 0, "a\nb", ErrTextoInvalido},
		{"sequência de escape do terminal", 0, "a\x1b[31mb", ErrTextoInvalido},
		{"bytes que não são UTF-8", 0, "\xff\xfe", ErrTextoInvalido},
		{"texto acima do limite", 0, strings.Repeat("a", LimiteTextoPorAcao+1), ErrTextoLongo},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := editorComRefazerPendente(t)

			err := e.Inserir(c.posicao, c.texto)

			esperarErro(t, err, c.erro)
			esperarTexto(t, e, "Olá")
			esperarPilhas(t, e, 1, 1)
		})
	}
}

// Defeito pego: limite medido em bytes (rejeitaria 1000 "é", que ocupam 2000
// bytes) em vez de caracteres.
func TestInserirContaCaracteresENaoBytesNoLimite(t *testing.T) {
	e := Novo()
	noLimite := strings.Repeat("é", LimiteTextoPorAcao)

	if err := e.Inserir(0, noLimite); err != nil {
		t.Fatalf("texto com exatamente %d caracteres deveria ser aceito: %v", LimiteTextoPorAcao, err)
	}
	if e.Tamanho() != LimiteTextoPorAcao {
		t.Fatalf("Tamanho() = %d, esperado %d", e.Tamanho(), LimiteTextoPorAcao)
	}
}

// ---------- Apagar ----------

// Defeito pego: remoção do trecho errado, texto removido devolvido errado
// (ele é a base do Desfazer) ou índice contado em bytes.
func TestApagarRemoveEDevolveOTextoRemovido(t *testing.T) {
	casos := []struct {
		nome       string
		inicial    string
		posicao    int
		quantidade int
		removido   string
		esperado   string
	}{
		{"do começo", "Olá mundo!", 0, 4, "Olá ", "mundo!"},
		{"do meio, depois de acento", "Olá mundo!", 5, 3, "und", "Olá mo!"},
		{"o último caractere", "Olá mundo!", 9, 1, "!", "Olá mundo"},
		{"tudo", "Olá", 0, 3, "Olá", ""},
		{"emoji conta como um caractere", "a😀b", 1, 1, "😀", "ab"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := Novo()
			if err := e.Inserir(0, c.inicial); err != nil {
				t.Fatalf("preparação: %v", err)
			}

			removido, err := e.Apagar(c.posicao, c.quantidade)

			if err != nil {
				t.Fatalf("Apagar(%d, %d) devolveu erro: %v", c.posicao, c.quantidade, err)
			}
			if removido != c.removido {
				t.Fatalf("Apagar devolveu %q, esperado %q", removido, c.removido)
			}
			esperarTexto(t, e, c.esperado)
		})
	}
}

// Defeito pego: faltar validação de posição ou quantidade (panic ao fatiar o
// texto), estouro de inteiro em posição+quantidade, ou ação inválida mexendo
// nas pilhas.
func TestApagarInvalidoDevolveErroENaoMudaNada(t *testing.T) {
	casos := []struct {
		nome       string
		posicao    int
		quantidade int
		erro       error
	}{
		{"quantidade zero", 0, 0, ErrQuantidadeInvalida},
		{"quantidade negativa", 0, -3, ErrQuantidadeInvalida},
		{"posição negativa", -1, 1, ErrPosicaoInvalida},
		{"posição igual ao tamanho do texto", 9, 1, ErrPosicaoInvalida},
		{"intervalo passa do fim", 7, 3, ErrIntervaloInvalido},
		{"quantidade maior que o texto", 0, 10, ErrIntervaloInvalido},
		{"quantidade gigante, sem estourar o inteiro", 1, math.MaxInt, ErrIntervaloInvalido},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := editorDoRoteiro(t)
			if _, err := e.Desfazer(); err != nil { // texto "Olá mundo", Desfazer=2, Refazer=1
				t.Fatalf("preparação: %v", err)
			}

			_, err := e.Apagar(c.posicao, c.quantidade)

			esperarErro(t, err, c.erro)
			esperarTexto(t, e, "Olá mundo")
			esperarPilhas(t, e, 2, 1)
		})
	}
}

// Defeito pego: Apagar num texto vazio falhar com panic ou com uma mensagem
// que não explica o problema.
func TestApagarEmEditorVazioDevolveErroProprio(t *testing.T) {
	e := Novo()

	_, err := e.Apagar(0, 1)

	esperarErro(t, err, ErrEditorVazio)
	esperarPilhas(t, e, 0, 0)
}

// ---------- Desfazer e Refazer ----------

// Este é o exemplo explicado no vídeo. Defeito pego: Desfazer/Refazer tirando
// da ponta errada, esquecendo de passar a ação para a outra pilha ou devolvendo
// a ação errada.
func TestDesfazerERefazerSeguemALIFODasDuasPilhas(t *testing.T) {
	e := editorDoRoteiro(t) // Desfazer (topo→base): "!", " mundo", "Olá"
	esperarTexto(t, e, "Olá mundo!")
	esperarPilhas(t, e, 3, 0)

	passos := []struct {
		operacao string
		aplicar  func() (Acao, error)
		acao     Acao
		texto    string
		desfazer int
		refazer  int
	}{
		{"Desfazer", e.Desfazer, Acao{Tipo: Insercao, Posicao: 9, Texto: "!"}, "Olá mundo", 2, 1},
		{"Desfazer", e.Desfazer, Acao{Tipo: Insercao, Posicao: 3, Texto: " mundo"}, "Olá", 1, 2},
		{"Refazer", e.Refazer, Acao{Tipo: Insercao, Posicao: 3, Texto: " mundo"}, "Olá mundo", 2, 1}, // volta primeiro o último desfeito
		{"Refazer", e.Refazer, Acao{Tipo: Insercao, Posicao: 9, Texto: "!"}, "Olá mundo!", 3, 0},
	}

	for i, p := range passos {
		acao, err := p.aplicar()
		if err != nil {
			t.Fatalf("passo %d (%s) devolveu erro: %v", i+1, p.operacao, err)
		}
		if acao != p.acao {
			t.Fatalf("passo %d (%s) devolveu a ação %+v, esperado %+v", i+1, p.operacao, acao, p.acao)
		}
		esperarTexto(t, e, p.texto)
		esperarPilhas(t, e, p.desfazer, p.refazer)
	}
}

// Defeito pego: a inversa de uma remoção não reinserir o mesmo texto na mesma
// posição (inclusive depois de caracteres acentuados), e Refazer não apagar de
// novo.
func TestDesfazerEmRefazerDeApagarVoltamOTextoNaPosicaoOriginal(t *testing.T) {
	e := Novo()
	if err := e.Inserir(0, "Olá mundo!"); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	if _, err := e.Apagar(5, 3); err != nil { // tira "und"
		t.Fatalf("preparação: %v", err)
	}
	esperarTexto(t, e, "Olá mo!")

	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("Desfazer devolveu erro: %v", err)
	}
	esperarTexto(t, e, "Olá mundo!")

	if _, err := e.Refazer(); err != nil {
		t.Fatalf("Refazer devolveu erro: %v", err)
	}
	esperarTexto(t, e, "Olá mo!")
}

// Defeito pego: Desfazer/Refazer com pilha vazia derrubar o programa, devolver
// erro genérico ou alterar o texto.
func TestDesfazerERefazerSemAcoesDevolvemErroENaoMudamNada(t *testing.T) {
	e := Novo()

	_, err := e.Desfazer()
	esperarErro(t, err, ErrNadaParaDesfazer)
	_, err = e.Refazer()
	esperarErro(t, err, ErrNadaParaRefazer)

	// Também depois de desfazer tudo e de refazer tudo.
	if err := e.Inserir(0, "abc"); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	_, err = e.Refazer()
	esperarErro(t, err, ErrNadaParaRefazer)
	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("Desfazer devolveu erro: %v", err)
	}
	_, err = e.Desfazer()
	esperarErro(t, err, ErrNadaParaDesfazer)

	esperarTexto(t, e, "")
	esperarPilhas(t, e, 0, 1)
}

// Defeito pego: o "futuro" desfeito continuar disponível depois de uma ação
// nova (Refazer traria de volta algo que já não combina com o texto).
func TestAcaoNovaEsvaziaAPilhaDeRefazer(t *testing.T) {
	novasAcoes := []struct {
		nome  string
		fazer func(e *Editor) error
	}{
		{"inserção", func(e *Editor) error { return e.Inserir(3, "?") }},
		{"remoção", func(e *Editor) error { _, err := e.Apagar(0, 1); return err }},
	}

	for _, n := range novasAcoes {
		t.Run(n.nome, func(t *testing.T) {
			e := editorDoRoteiro(t)
			_, _ = e.Desfazer()
			_, _ = e.Desfazer() // texto "Olá", Refazer com 2 ações
			esperarPilhas(t, e, 1, 2)

			if err := n.fazer(e); err != nil {
				t.Fatalf("ação nova devolveu erro: %v", err)
			}

			esperarPilhas(t, e, 2, 0)
			if !e.RefazerVazia() {
				t.Fatal("a pilha de Refazer deveria estar vazia depois de uma ação nova")
			}
			_, err := e.Refazer()
			esperarErro(t, err, ErrNadaParaRefazer)
		})
	}
}

// ---------- Peek, IsEmpty e exibição do estado ----------

// Defeito pego: consulta do topo que remove a ação (virando Pop) ou que olha o
// elemento errado. O vídeo usa isso para mostrar "a próxima ação a desfazer".
func TestTopoDasPilhasMostraAProximaAcaoSemRemover(t *testing.T) {
	e := editorDoRoteiro(t)

	for i := 0; i < 2; i++ {
		got, err := e.TopoDesfazer()
		if err != nil || got != (Acao{Tipo: Insercao, Posicao: 9, Texto: "!"}) {
			t.Fatalf("TopoDesfazer() = (%+v, %v), esperado a inserção de \"!\"", got, err)
		}
	}
	esperarPilhas(t, e, 3, 0)
	_, err := e.TopoRefazer()
	esperarErro(t, err, ErrNadaParaRefazer)

	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("Desfazer devolveu erro: %v", err)
	}
	if got, err := e.TopoRefazer(); err != nil || got != (Acao{Tipo: Insercao, Posicao: 9, Texto: "!"}) {
		t.Fatalf("TopoRefazer() = (%+v, %v), esperado a inserção de \"!\"", got, err)
	}
	if got, err := e.TopoDesfazer(); err != nil || got != (Acao{Tipo: Insercao, Posicao: 3, Texto: " mundo"}) {
		t.Fatalf("TopoDesfazer() = (%+v, %v), esperado a inserção de \" mundo\"", got, err)
	}
	esperarPilhas(t, e, 2, 1)
}

// Defeito pego: consulta do topo numa pilha vazia derrubar o programa.
func TestTopoDeDesfazerEmEditorNovoDevolveErro(t *testing.T) {
	_, err := Novo().TopoDesfazer()

	esperarErro(t, err, ErrNadaParaDesfazer)
}

// Defeito pego: IsEmpty das pilhas desatualizado em relação ao histórico.
func TestDesfazerVaziaERefazerVaziaAcompanhamOHistorico(t *testing.T) {
	e := Novo()
	if err := e.Inserir(0, "a"); err != nil {
		t.Fatalf("preparação: %v", err)
	}
	if e.DesfazerVazia() || !e.RefazerVazia() {
		t.Fatalf("depois de inserir: DesfazerVazia=%t RefazerVazia=%t, esperado false/true", e.DesfazerVazia(), e.RefazerVazia())
	}

	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("Desfazer devolveu erro: %v", err)
	}

	if !e.DesfazerVazia() || e.RefazerVazia() {
		t.Fatalf("depois de desfazer: DesfazerVazia=%t RefazerVazia=%t, esperado true/false", e.DesfazerVazia(), e.RefazerVazia())
	}
}

// Defeito pego: painel das pilhas fora da ordem (base primeiro), sem as
// marcas de topo e base, ou mostrando a ação num formato diferente do que o
// vídeo e o manual explicam.
func TestEstadoDasPilhasMostraAsAcoesDoTopoParaABase(t *testing.T) {
	e := editorDoRoteiro(t)

	esperadoDesfazer := "[3] Inserir \"!\" @9  <- topo\n" +
		"[2] Inserir \" mundo\" @3\n" +
		"[1] Inserir \"Olá\" @0  <- base"
	if got := e.EstadoDesfazer(); got != esperadoDesfazer {
		t.Fatalf("EstadoDesfazer() =\n%s\nesperado:\n%s", got, esperadoDesfazer)
	}
	if got := e.EstadoRefazer(); got != "(pilha vazia)" {
		t.Fatalf("EstadoRefazer() = %q, esperado \"(pilha vazia)\"", got)
	}

	if _, err := e.Desfazer(); err != nil {
		t.Fatalf("Desfazer devolveu erro: %v", err)
	}

	if got := e.EstadoRefazer(); got != "[1] Inserir \"!\" @9  <- topo e base" {
		t.Fatalf("EstadoRefazer() = %q", got)
	}
}

// Defeito pego: Reiniciar deixar texto ou ações antigas para trás.
func TestReiniciarLimpaTextoEAsDuasPilhas(t *testing.T) {
	e := editorDoRoteiro(t)
	_, _ = e.Desfazer()

	e.Reiniciar()

	esperarTexto(t, e, "")
	esperarPilhas(t, e, 0, 0)
	if _, err := e.Desfazer(); !errors.Is(err, ErrNadaParaDesfazer) {
		t.Fatalf("Desfazer depois de Reiniciar: erro = %v, esperado ErrNadaParaDesfazer", err)
	}
}

// ---------- robustez ----------

// Se o histórico estivesse corrompido (não acontece pelo uso normal, só por
// defeito de programação), Desfazer deve devolver erro, deixar o texto como
// está e devolver a ação para a pilha em vez de perdê-la ou dar panic.
func TestDesfazerComHistoricoCorrompidoPreservaTudo(t *testing.T) {
	ruins := []struct {
		nome string
		acao Acao
	}{
		{"remover inserção em posição que não existe", Acao{Tipo: Insercao, Posicao: 50, Texto: "x"}},
		{"remover inserção cujo texto não está no editor", Acao{Tipo: Insercao, Posicao: 0, Texto: "zzz"}},
		{"reinserir remoção em posição que não existe", Acao{Tipo: Remocao, Posicao: 50, Texto: "x"}},
	}

	for _, r := range ruins {
		t.Run(r.nome, func(t *testing.T) {
			e := Novo()
			if err := e.Inserir(0, "abc"); err != nil {
				t.Fatalf("preparação: %v", err)
			}
			e.desfazer.Push(r.acao)

			_, err := e.Desfazer()

			esperarErro(t, err, ErrHistoricoInconsistente)
			esperarTexto(t, e, "abc")
			esperarPilhas(t, e, 2, 0)
			if topo, _ := e.TopoDesfazer(); topo != r.acao {
				t.Fatalf("a ação deveria voltar ao topo de Desfazer: topo = %+v, esperado %+v", topo, r.acao)
			}
		})
	}
}

// Mesma garantia para Refazer.
func TestRefazerComHistoricoCorrompidoPreservaTudo(t *testing.T) {
	ruins := []struct {
		nome string
		acao Acao
	}{
		{"refazer remoção cujo texto não está no editor", Acao{Tipo: Remocao, Posicao: 0, Texto: "zzz"}},
		{"refazer remoção em posição que não existe", Acao{Tipo: Remocao, Posicao: 50, Texto: "x"}},
		{"refazer inserção em posição que não existe", Acao{Tipo: Insercao, Posicao: 50, Texto: "x"}},
	}

	for _, r := range ruins {
		t.Run(r.nome, func(t *testing.T) {
			e := Novo()
			if err := e.Inserir(0, "abc"); err != nil {
				t.Fatalf("preparação: %v", err)
			}
			e.refazer.Push(r.acao)

			_, err := e.Refazer()

			esperarErro(t, err, ErrHistoricoInconsistente)
			esperarTexto(t, e, "abc")
			esperarPilhas(t, e, 1, 1)
			if topo, _ := e.TopoRefazer(); topo != r.acao {
				t.Fatalf("a ação deveria voltar ao topo de Refazer: topo = %+v, esperado %+v", topo, r.acao)
			}
		})
	}
}

// ---------- teste de modelo ----------

func runas(texto string) []rune { return []rune(texto) }

// modeloInserir e modeloApagar são a "resposta certa" escrita de outro jeito
// (com slices de runes, só no teste) para conferir o editor sem repetir a
// lógica dele.
func modeloInserir(texto string, posicao int, novo string) string {
	r := runas(texto)
	return string(r[:posicao]) + novo + string(r[posicao:])
}

func modeloApagar(texto string, posicao, quantidade int) (resultado, removido string) {
	r := runas(texto)
	return string(r[:posicao]) + string(r[posicao+quantidade:]), string(r[posicao : posicao+quantidade])
}

// Defeito pego: qualquer combinação de operações que faça o editor divergir de
// um histórico linear "de livro": ações novas cortam o futuro, Desfazer volta
// um estado, Refazer avança um estado, e o tamanho das pilhas acompanha. A
// sequência é sorteada com semente fixa (sempre a mesma) e mistura acentos e
// emoji.
func TestSequenciaAleatoriaBateComHistoricoLinear(t *testing.T) {
	sorteio := rand.New(rand.NewSource(20261205))
	alfabeto := runas("abcxyz áéíóú😀 ")

	textoAleatorio := func(tamanho int) string {
		var sb strings.Builder
		for i := 0; i < tamanho; i++ {
			sb.WriteRune(alfabeto[sorteio.Intn(len(alfabeto))])
		}
		return sb.String()
	}

	e := Novo()
	estados := []string{""} // estados[i] = texto depois de i ações "vivas"
	atual := 0              // posição no histórico

	for passo := 1; passo <= 5000; passo++ {
		tam := len(runas(estados[atual]))
		descricao := ""

		switch sorteio.Intn(6) {
		case 0, 1, 2: // inserir
			posicao := sorteio.Intn(tam + 1)
			novo := textoAleatorio(1 + sorteio.Intn(6))
			descricao = "Inserir"
			if err := e.Inserir(posicao, novo); err != nil {
				t.Fatalf("passo %d: Inserir(%d, %q) devolveu erro: %v", passo, posicao, novo, err)
			}
			estados = append(estados[:atual+1], modeloInserir(estados[atual], posicao, novo))
			atual++

		case 3: // apagar
			descricao = "Apagar"
			if tam == 0 {
				if _, err := e.Apagar(0, 1); !errors.Is(err, ErrEditorVazio) {
					t.Fatalf("passo %d: Apagar em editor vazio: erro = %v", passo, err)
				}
				break
			}
			posicao := sorteio.Intn(tam)
			quantidade := 1 + sorteio.Intn(tam-posicao)
			esperado, esperadoRemovido := modeloApagar(estados[atual], posicao, quantidade)
			removido, err := e.Apagar(posicao, quantidade)
			if err != nil || removido != esperadoRemovido {
				t.Fatalf("passo %d: Apagar(%d, %d) = (%q, %v), esperado (%q, nil)", passo, posicao, quantidade, removido, err, esperadoRemovido)
			}
			estados = append(estados[:atual+1], esperado)
			atual++

		case 4: // desfazer
			descricao = "Desfazer"
			_, err := e.Desfazer()
			if atual == 0 {
				esperarErro(t, err, ErrNadaParaDesfazer)
			} else if err != nil {
				t.Fatalf("passo %d: Desfazer devolveu erro: %v", passo, err)
			} else {
				atual--
			}

		case 5: // refazer
			descricao = "Refazer"
			_, err := e.Refazer()
			if atual == len(estados)-1 {
				esperarErro(t, err, ErrNadaParaRefazer)
			} else if err != nil {
				t.Fatalf("passo %d: Refazer devolveu erro: %v", passo, err)
			} else {
				atual++
			}
		}

		if got := e.Texto(); got != estados[atual] {
			t.Fatalf("passo %d (%s): Texto() = %q, esperado %q", passo, descricao, got, estados[atual])
		}
		if e.QtdDesfazer() != atual || e.QtdRefazer() != len(estados)-1-atual {
			t.Fatalf("passo %d (%s): pilhas Desfazer/Refazer = %d/%d, esperado %d/%d",
				passo, descricao, e.QtdDesfazer(), e.QtdRefazer(), atual, len(estados)-1-atual)
		}
	}
}

// ---------- validação exposta para a interface ----------

// Defeito pego: a mesma mensagem para causas diferentes (quem errou por
// causa de um arquivo em Latin-1 leria que digitou um caractere de controle).
func TestMensagemDeTextoInvalidoDizACausa(t *testing.T) {
	casos := []struct{ nome, texto, mensagem string }{
		{"caractere de controle", "a\tb",
			"o texto tem caracteres inválidos: tabulação, escape e outros caracteres de controle não são aceitos"},
		{"bytes fora do UTF-8", "Ol\xe1",
			"o texto tem caracteres inválidos: não está em UTF-8 (se veio de um arquivo, salve-o como UTF-8)"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := ValidarTexto(c.texto)

			esperarErro(t, err, ErrTextoInvalido)
			if err.Error() != c.mensagem {
				t.Fatalf("mensagem = %q, esperado %q", err.Error(), c.mensagem)
			}
		})
	}
}

// Defeito pego: a interface pré-validar o texto com um critério diferente do
// que Inserir aplica (ela aceitaria um texto e o editor o recusaria depois de
// o usuário já ter informado a posição).
func TestValidarTextoUsaOMesmoCriterioDeInserir(t *testing.T) {
	casos := []struct {
		nome  string
		texto string
		erro  error
	}{
		{"texto comum", "Olá, mundo!", nil},
		{"vazio", "", ErrTextoVazio},
		{"tabulação", "a\tb", ErrTextoInvalido},
		{"acima do limite", strings.Repeat("a", LimiteTextoPorAcao+1), ErrTextoLongo},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := ValidarTexto(c.texto)

			if c.erro == nil && err != nil {
				t.Fatalf("ValidarTexto(%q) = %v, esperado nil", c.texto, err)
			}
			if c.erro != nil {
				esperarErro(t, err, c.erro)
			}
		})
	}
}
