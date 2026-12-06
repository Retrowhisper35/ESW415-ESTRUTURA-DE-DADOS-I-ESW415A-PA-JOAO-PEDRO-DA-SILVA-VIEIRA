package cli

import (
	"strings"
	"testing"
)

// Cada teste diz, no comentário, qual defeito de implementação ele pegaria.

// Defeito pego: colunas desalinhadas (largura calculada em bytes em vez de
// caracteres, ou sem considerar o título), separador faltando ou espaços
// sobrando no fim das linhas.
func TestColunasAlinhamAsDuasPilhasLadoALado(t *testing.T) {
	got := colunas(
		"PILHA DESFAZER (2)", "[2] A  <- topo\n[1] B  <- base",
		"PILHA REFAZER (0)", "(pilha vazia)",
	)

	esperado := "  PILHA DESFAZER (2)  |  PILHA REFAZER (0)\n" +
		"  [2] A  <- topo      |  (pilha vazia)\n" +
		"  [1] B  <- base      |\n"
	if got != esperado {
		t.Fatalf("colunas() =\n%s\nesperado:\n%s", got, esperado)
	}
}

// Defeito pego: padding por bytes: "á" ocupa 2 bytes e desalinharia a coluna.
func TestColunasContamCaracteresEmVezDeBytes(t *testing.T) {
	got := colunas(
		"ESQ", "ááá",
		"DIR", "x",
	)

	esperado := "  ESQ  |  DIR\n" +
		"  ááá  |  x\n"
	if got != esperado {
		t.Fatalf("colunas() =\n%s\nesperado:\n%s", got, esperado)
	}
}

// Defeito pego: layout vertical sem separar as pilhas ou sem recuar as linhas.
func TestEmpilhadasMostraUmaPilhaSobreAOutra(t *testing.T) {
	got := empilhadas(
		"PILHA DESFAZER (2)", "[2] A  <- topo\n[1] B  <- base",
		"PILHA REFAZER (0)", "(pilha vazia)",
	)

	esperado := "  PILHA DESFAZER (2)\n" +
		"  [2] A  <- topo\n" +
		"  [1] B  <- base\n" +
		"\n" +
		"  PILHA REFAZER (0)\n" +
		"  (pilha vazia)\n"
	if got != esperado {
		t.Fatalf("empilhadas() =\n%s\nesperado:\n%s", got, esperado)
	}
}

// Defeito pego: escolher sempre o mesmo layout, ou deixar o lado a lado
// estourar a largura do terminal quando o conteúdo é largo demais.
func TestPainelPilhasEscolheOLayout(t *testing.T) {
	estreito := "[1] x  <- topo e base"
	largo := strings.Repeat("x", 90)

	casos := []struct {
		nome      string
		corpoEsq  string
		vertical  bool
		ladoALado bool // esperado: colunas separadas por "|"
	}{
		{"padrão cabe: lado a lado", estreito, false, true},
		{"pedido do usuário: vertical", estreito, true, false},
		{"largo demais: volta para vertical sozinho", largo, false, false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := painelPilhas("PILHA DESFAZER (1)", c.corpoEsq, "PILHA REFAZER (0)", "(pilha vazia)", c.vertical)

			if temColunas := strings.Contains(got, "  |  "); temColunas != c.ladoALado {
				t.Fatalf("lado a lado = %t, esperado %t.\n%s", temColunas, c.ladoALado, got)
			}
			if !strings.Contains(got, "PILHA DESFAZER (1)") || !strings.Contains(got, "PILHA REFAZER (0)") {
				t.Fatalf("as duas pilhas deveriam aparecer.\n%s", got)
			}
		})
	}
}

// Defeito pego: régua que não bate com os caracteres do texto (posição
// errada na hora de inserir/apagar), dezenas faltando ou plural errado.
func TestPainelTextoMostraTextoEReguaDePosicoes(t *testing.T) {
	casos := []struct {
		nome     string
		texto    string
		esperado string
	}{
		{"vazio", "", "TEXTO (0 caracteres):\n  (texto vazio)\n"},
		{"um caractere", "a", "TEXTO (1 caractere):\n  |a|\n   0\n"},
		{"com acento: a régua conta caracteres", "Olá mundo!",
			"TEXTO (10 caracteres):\n  |Olá mundo!|\n   0123456789\n"},
		{"mais de dez: régua com dezenas", "Olá mundo! Tudo bem?",
			"TEXTO (20 caracteres):\n  |Olá mundo! Tudo bem?|\n   0         1\n   01234567890123456789\n"},
		{"espaços nas pontas ficam visíveis", " a ",
			"TEXTO (3 caracteres):\n  | a |\n   012\n"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := painelTexto(c.texto); got != c.esperado {
				t.Fatalf("painelTexto(%q) =\n%q\nesperado:\n%q", c.texto, got, c.esperado)
			}
		})
	}
}

// Defeito pego: fronteira errada do limite (texto de exatamente 60
// caracteres perdendo a régua).
func TestPainelTextoDeSessentaCaracteresAindaTemRegua(t *testing.T) {
	got := painelTexto(strings.Repeat("a", 60))

	esperarContem(t, got,
		"   0         1         2         3         4         5\n",
		"   "+strings.Repeat("0123456789", 6)+"\n",
	)
	esperarNaoContem(t, got, "omitida")
}

// Defeito pego: régua gigante (ou desalinhada) para textos que não cabem na
// linha do terminal.
func TestPainelTextoLongoOmiteARegua(t *testing.T) {
	texto := strings.Repeat("a", 61)

	got := painelTexto(texto)

	if !strings.Contains(got, "|"+texto+"|") {
		t.Fatalf("o texto completo deveria aparecer.\n%s", got)
	}
	if strings.Contains(got, "0123456789") {
		t.Fatalf("a régua deveria ser omitida para textos com mais de 60 caracteres.\n%s", got)
	}
	if !strings.Contains(got, "régua de posições omitida") {
		t.Fatalf("deveria avisar que a régua foi omitida.\n%s", got)
	}
}
