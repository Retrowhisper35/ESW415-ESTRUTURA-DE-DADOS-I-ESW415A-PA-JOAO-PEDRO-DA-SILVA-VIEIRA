# Requisitos Funcionais (RF)

Editor de Texto com Desfazer e Refazer — Trabalho Final de Estrutura de Dados 1 (Pilha / Stack, LIFO).

Cada requisito diz o que o sistema oferece ao usuário, as regras que valem, onde está no código e quais testes automáticos o verificam. As mensagens citadas entre aspas são as que o programa mostra de fato.

## Resumo

| RF | Funcionalidade | Opção do menu |
|---|---|---|
| RF01 | Mostrar o menu e o estado inicial | (ao abrir) |
| RF02 | Inserir texto numa posição | 1 |
| RF03 | Apagar um trecho do texto | 2 |
| RF04 | Desfazer a última ação | 3 |
| RF05 | Refazer a última ação desfeita | 4 |
| RF06 | Descartar o Refazer quando houver ação nova | 1 e 2 |
| RF07 | Mostrar o estado depois de cada operação | todas |
| RF08 | Consultar os topos das pilhas (Peek e IsEmpty) | 5 |
| RF09 | Ver o estado atual | 6 |
| RF10 | Demonstração guiada do exemplo | 7 |
| RF11 | Reiniciar o editor | 8 |
| RF12 | Alternar o layout das pilhas | 9 |
| RF13 | Validar as entradas e mostrar mensagens de confirmação e erro | todas |
| RF14 | Sair do programa | 0 |

---

## RF01 — Mostrar o menu e o estado inicial

Ao abrir, o sistema mostra o título, o estado inicial (texto vazio e as duas pilhas vazias) e um menu numerado de 0 a 9, e pede "Escolha uma opção:".

- **Regras:** o menu volta a aparecer depois de cada operação, até o usuário escolher 0.
- **Código:** `cli/cli.go` → `Executar`, constantes `banner` e `menu`.
- **Testes:** `TestMenuApareceEOpcaoZeroEncerra`, `TestEstadoInicialMostraTextoVazioEDuasPilhasVazias`.

## RF02 — Inserir texto numa posição

O usuário digita um texto e a posição onde ele entra. O texto é inserido e a ação é **empilhada (Push) na pilha DESFAZER**.

- **Entradas:** o texto (1 a 1000 caracteres, sem caracteres de controle) e a posição, de 0 até o tamanho atual do texto. Enter na posição insere no fim.
- **Regras:**
  - o texto é validado **antes** de pedir a posição;
  - as posições contam caracteres, não bytes ("á" e "😀" ocupam uma posição cada);
  - entrada inválida não altera nada (nem o texto, nem as pilhas).
- **Saída:** "OK: texto inserido na posição N." e "Push: a ação Inserir "…" @N foi empilhada em DESFAZER."
- **Código:** `editor/editor.go` → `Inserir`, `registrar`; `cli/cli.go` → `menuInserir`.
- **Testes:** `TestInserirNoFimMostraConfirmacaoTextoEPilhas`, `TestInserirNoMeioUsaAPosicaoInformada`, `TestTextoInvalidoEhRecusadoAntesDePedirAPosicao` e os testes de `Inserir` em `editor_test.go`.

## RF03 — Apagar um trecho do texto

O usuário informa quantos caracteres apagar e a posição inicial. O trecho é removido e a ação (com o texto apagado) é **empilhada (Push) na pilha DESFAZER**.

- **Entradas:** a quantidade (Enter = 1) e a posição inicial, de 0 até o último caractere (Enter = apagar os últimos caracteres).
- **Regras:**
  - com o texto vazio, avisa logo, sem pedir os números;
  - o trecho não pode passar do fim do texto;
  - entrada inválida não altera nada.
- **Saída:** "OK: trecho apagado (N caracteres, a partir da posição P)." e o Push da ação "Apagar".
- **Código:** `editor/editor.go` → `Apagar`; `cli/cli.go` → `menuApagar`.
- **Testes:** `TestApagarPorQuantidadeEPosicao`, `TestApagarComEnterApagaOUltimoCaractere`, `TestApagarComTextoVazioAvisaSemPedirDados`, `TestApagarAlemDoFimMostraErroENaoMudaOTexto`.

## RF04 — Desfazer a última ação

Desfaz a ação mais recente: **Pop** na pilha DESFAZER, aplica no texto o efeito contrário (apagar o que foi inserido, ou reinserir o que foi apagado) e faz **Push** da ação na pilha REFAZER.

- **Regras:** desfazer várias vezes segue a ordem LIFO, da ação mais recente para a mais antiga.
- **Pilha vazia:** "ERRO: não há nenhuma ação para desfazer." e "A pilha DESFAZER está vazia (IsEmpty = sim); nada foi alterado." O programa continua normalmente.
- **Código:** `editor/editor.go` → `Desfazer`; `editor/acao.go` → `Inversa`; `cli/cli.go` → `desfazer`.
- **Testes:** `TestDesfazerERefazerPeloMenuMostramPopEPush`, `TestDesfazerERefazerSemAcoesMostramErroEOProgramaContinua` e os testes de LIFO em `editor_test.go`.

## RF05 — Refazer a última ação desfeita

Refaz a última ação desfeita: **Pop** na pilha REFAZER, aplica a ação de novo no texto e faz **Push** dela na pilha DESFAZER.

- **Regras:** refazer várias vezes também segue a ordem LIFO: volta primeiro a última ação desfeita.
- **Pilha vazia:** "ERRO: não há nenhuma ação para refazer." e "A pilha REFAZER está vazia (IsEmpty = sim); nada foi alterado."
- **Código:** `editor/editor.go` → `Refazer`; `cli/cli.go` → `refazer`.
- **Testes:** os mesmos do RF04.

## RF06 — Descartar o Refazer quando houver ação nova

Se o usuário desfez ações e, em vez de refazer, faz uma ação nova (inserir ou apagar), a pilha REFAZER é **esvaziada**, porque aquele "futuro" deixou de existir.

- **Saída:** "A pilha REFAZER foi esvaziada: N ações desfeitas não podem mais ser refeitas." (só quando havia algo nela).
- **Regras:** uma ação **inválida** não esvazia o Refazer.
- **Código:** `editor/editor.go` → `registrar`; `cli/cli.go` → `notaRefazerEsvaziada`.
- **Testes:** `TestAcaoNovaAvisaQueRefazerFoiEsvaziada`, `TestAvisoDeRefazerEsvaziadaContaAsAcoesDescartadas` e os testes da regra em `editor_test.go`.

## RF07 — Mostrar o estado depois de cada operação

Depois de cada operação, o sistema mostra:

1. o **texto** entre barras (para os espaços das pontas ficarem visíveis), a quantidade de caracteres e uma **régua de posições** (até 60 caracteres);
2. as **duas pilhas**, do topo para a base, com a numeração por ordem de chegada e as marcas `<- topo` e `<- base` (é a operação **Exibir** da pilha);
3. a **próxima ação a desfazer** e a **próxima a refazer**, obtidas com **Peek**.

- **Código:** `cli/render.go` → `painelEstado`, `painelTexto`, `painelPilhas`; `pilha/pilha.go` → `Exibir`.
- **Testes:** `render_test.go` inteiro e `TestConfirmacaoCanceladaMostraOEstado`.

## RF08 — Consultar os topos das pilhas

Mostra, sem remover nada, o resultado de **IsEmpty** e de **Peek** para as duas pilhas.

- **Saída (exemplo):** `DESFAZER  IsEmpty: não | Peek: Inserir "Olá" @0`
- **Código:** `cli/cli.go` → `consultarTopos`; `editor/editor.go` → `DesfazerVazia`, `RefazerVazia`, `TopoDesfazer`, `TopoRefazer`.
- **Testes:** `TestConsultarToposMostraIsEmptyEPeekSemRemover` e os testes de Peek em `editor_test.go`.

## RF09 — Ver o estado atual

Mostra de novo o painel do RF07, sem alterar nada.

- **Código:** `cli/cli.go` → `mostrarEstado`.

## RF10 — Demonstração guiada

Executa, passo a passo, o exemplo "Olá", " mundo", "!": três inserções, dois Desfazer, um Refazer, uma ação nova que esvazia o Refazer e uma tentativa de Refazer com a pilha vazia. Antes de cada um dos 8 passos explica o que vai acontecer e espera o Enter.

- **Regras:** se o editor já tiver conteúdo, pede confirmação antes de reiniciá-lo.
- **Código:** `cli/cli.go` → `demonstracao`, `descricaoDoPasso`, `executarPasso`.
- **Testes:** `TestDemonstracaoGuiadaPercorreOExemploDoVideo`, `TestDemonstracaoPedeConfirmacaoQuandoHaConteudo`.

## RF11 — Reiniciar o editor

Apaga o texto e esvazia as duas pilhas, depois de o usuário confirmar com "s" (ou "sim").

- **Regras:** "n" (ou "não") cancela; qualquer outra resposta cancela com uma mensagem de erro.
- **Código:** `cli/cli.go` → `reiniciar`; `editor/editor.go` → `Reiniciar`.
- **Testes:** `TestReiniciarPedeConfirmacaoEAceitaSoRespostasValidas`, `TestConfirmacaoCanceladaMostraOEstado`.

## RF12 — Alternar o layout das pilhas

Alterna entre mostrar as pilhas lado a lado (padrão) e uma sobre a outra. Se o conteúdo for largo demais para caber lado a lado em 100 colunas, o sistema usa o layout vertical sozinho.

- **Código:** `cli/cli.go` → `alternarLayout`; `cli/render.go` → `painelPilhas`.
- **Testes:** `TestAlternarLayoutDasPilhas`, `TestPainelPilhasEscolheOLayout`.

## RF13 — Validar as entradas e mostrar mensagens claras

Toda entrada é conferida antes de ser usada. Resultados certos começam com "OK:" e problemas com "ERRO:", seguidos do que fazer (por exemplo, a faixa de posições válida). Detalhes da operação nas pilhas aparecem recuados logo abaixo.

- **Regras:**
  - opção fora de 0 a 9, número que não é inteiro, posição ou quantidade fora da faixa, texto vazio, com caracteres de controle ou com mais de 1000 caracteres: tudo é recusado com mensagem e **nada muda**;
  - entradas enormes aparecem cortadas nas mensagens;
  - o fim da entrada (Ctrl+Z no Windows, Ctrl+D no Linux e no macOS) encerra o programa sem erro.
- **Código:** `cli/cli.go` → `lerLinha`, `lerInteiro`, `confirmar`, `citar`; `editor/editor.go` → `ValidarTexto`.
- **Testes:** todos os testes de entrada inválida de `cli_test.go` e `editor_test.go`, e `TestEntradasAleatoriasNaoDerrubamNemTravamOPrograma` (400 sessões sorteadas).

## RF14 — Sair do programa

A opção 0 encerra com "Até logo!", sem ler mais nada da entrada.

- **Código:** `cli/cli.go` → `executarOpcao`, `Executar`.
- **Testes:** `TestOpcaoZeroEncerraNaHoraEIgnoraORestoDaEntrada`.

---

## Rastreabilidade: operações obrigatórias da Pilha

O enunciado (seção 3.4) exige cinco operações. Esta tabela mostra onde cada uma foi implementada e onde o usuário a vê funcionando.

| Operação exigida | Implementação | Usada em | Visível para o usuário |
|---|---|---|---|
| Push (empilhar) | `Pilha.Push` | RF02, RF03, RF04, RF05 | "Push: a ação … foi empilhada em DESFAZER." |
| Pop (desempilhar com retorno do elemento) | `Pilha.Pop` | RF04, RF05 | "OK: ação desfeita: …" mostra o elemento devolvido |
| Peek/Top (consultar o topo sem remover) | `Pilha.Peek` | RF07, RF08 | "Próxima a desfazer (Peek): …" |
| IsEmpty (verificação de vacuidade) | `Pilha.IsEmpty` | RF08, RF10 | "IsEmpty: sim/não" na consulta; a demonstração usa para saber se o editor já tem conteúdo |
| Exibição do estado atual | `Pilha.Exibir` | RF07, RF09 | as duas pilhas, do topo para a base |

Pop e Peek também verificam a pilha vazia (a mesma condição do IsEmpty, `topo == nil`) e, nesse caso, devolvem o erro `ErrPilhaVazia` em vez de travar. É esse erro que o editor transforma em "não há nenhuma ação para desfazer" (RF04) e "não há nenhuma ação para refazer" (RF05).
