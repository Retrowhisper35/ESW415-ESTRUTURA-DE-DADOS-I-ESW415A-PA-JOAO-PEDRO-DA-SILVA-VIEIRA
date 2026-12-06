package editor

import "testing"

// Defeito pego: Inversa que não troca o tipo, ou que mexe na posição ou no
// texto (o Desfazer reverteria a ação errada).
func TestInversaTrocaSoOTipoEVoltaAoOriginal(t *testing.T) {
	inserir := Acao{Tipo: Insercao, Posicao: 4, Texto: "abc"}
	apagar := Acao{Tipo: Remocao, Posicao: 4, Texto: "abc"}

	if got := inserir.Inversa(); got != apagar {
		t.Fatalf("Inversa() de inserção = %+v, esperado %+v", got, apagar)
	}
	if got := apagar.Inversa(); got != inserir {
		t.Fatalf("Inversa() de remoção = %+v, esperado %+v", got, inserir)
	}
	if got := inserir.Inversa().Inversa(); got != inserir {
		t.Fatalf("a inversa da inversa = %+v, esperado a ação original %+v", got, inserir)
	}
}

// Defeito pego: descrição que não mostra o tipo, o texto ou a posição, texto
// longo estourando a largura do painel, ou abreviação contando bytes (o que
// cortaria um caractere acentuado ao meio).
func TestStringDescreveAAcaoEAbreviaTextoLongo(t *testing.T) {
	casos := []struct {
		nome     string
		acao     Acao
		esperado string
	}{
		{"inserção", Acao{Tipo: Insercao, Posicao: 0, Texto: "Olá"}, `Inserir "Olá" @0`},
		{"remoção", Acao{Tipo: Remocao, Posicao: 9, Texto: "!"}, `Apagar "!" @9`},
		{"espaço no começo aparece entre aspas", Acao{Tipo: Insercao, Posicao: 3, Texto: " mundo"}, `Inserir " mundo" @3`},
		{"12 caracteres cabem inteiros", Acao{Tipo: Insercao, Posicao: 0, Texto: "abcdefghijkl"}, `Inserir "abcdefghijkl" @0`},
		{"13 caracteres são abreviados", Acao{Tipo: Insercao, Posicao: 0, Texto: "abcdefghijklm"}, `Inserir "abcdefghijkl"... @0`},
		{"abrevia por caracteres, não por bytes", Acao{Tipo: Remocao, Posicao: 2, Texto: "ááááááááááááá"}, `Apagar "áááááááááááá"... @2`},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := c.acao.String(); got != c.esperado {
				t.Fatalf("String() = %s, esperado %s", got, c.esperado)
			}
		})
	}
}
