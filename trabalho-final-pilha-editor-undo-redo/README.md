# Editor de Texto com Desfazer e Refazer (Pilha / Stack, LIFO)

Trabalho Final (Atividade 27) de **Estrutura de Dados 1 (ESW415A)**, Engenharia de Software, UniRV Campus Rio Verde.
Professor: Vinícius Martinez de Oliveira.

Um editor de texto de terminal em que cada ação do usuário (inserir ou apagar um trecho) pode ser **desfeita** (Ctrl+Z) e **refeita** (Ctrl+Y). O histórico é guardado em **duas pilhas** (Desfazer e Refazer) implementadas à mão, só com **nós e ponteiros**, em Go.

| Integrante | Matrícula |
|---|---|
| João Pedro da Silva Vieira | *(preencher)* |
| Cauã Marques | *(preencher)* |
| José Silva | *(preencher)* |

**Documentação:**
[Requisitos Funcionais](docs/01-requisitos-funcionais.md) ·
[Requisitos Não Funcionais](docs/02-requisitos-nao-funcionais.md) ·
[Manual do Usuário](docs/03-manual-do-usuario.md)

---

## O problema e por que uma Pilha

Quem edita um texto precisa voltar atrás com segurança: desfazer a **última** coisa que fez, depois a anterior, e assim por diante. A primeira ação a ser desfeita é sempre a mais recente. Esse comportamento, *o último a entrar é o primeiro a sair*, é o **LIFO**, e a estrutura que funciona exatamente assim é a **Pilha**: só se coloca e só se tira pelo topo, sem acesso aos elementos do meio.

Uma fila não serviria: ela devolveria primeiro a ação mais antiga. Com a pilha, o histórico só pode ser percorrido na ordem certa, e empilhar e desempilhar custam **O(1)**.

## Como executar

**Pré-requisito:** Go instalado ([go.dev/dl](https://go.dev/dl/)). O `go.mod` da raiz do repositório pede **Go 1.26.5**; com qualquer Go a partir do 1.21 instalado, o próprio comando `go` baixa essa versão sozinho na primeira execução.

A partir da **raiz do repositório**:

```bash
go run ./trabalho-final-pilha-editor-undo-redo
```

Ou de **dentro desta pasta**:

```bash
cd trabalho-final-pilha-editor-undo-redo
go run .
```

Para gerar um executável (dentro desta pasta):

```bash
go build -o editor-undo-redo.exe .   # Windows
go build -o editor-undo-redo .       # Linux e macOS
```

O passo a passo completo, com exemplos de cada opção do menu, está no [Manual do Usuário](docs/03-manual-do-usuario.md).

## Como rodar os testes

Da raiz do repositório:

```bash
go test ./trabalho-final-pilha-editor-undo-redo/...            # todos os testes
go test -v ./trabalho-final-pilha-editor-undo-redo/pilha       # testes da pilha, um por linha
go test -cover ./trabalho-final-pilha-editor-undo-redo/...     # cobertura por pacote
go test -run '^$' -bench . ./trabalho-final-pilha-editor-undo-redo/pilha   # tempo de Push+Pop
```

São 76 testes (com mais 78 casos de subteste), que cobrem o LIFO, as pilhas vazias, a regra do Refazer, acentos e emojis, entradas inválidas e 400 sessões de uso sorteadas que não podem derrubar o programa.

## Estrutura do projeto

```text
trabalho-final-pilha-editor-undo-redo/
├── main.go                  liga a interface ao teclado e à tela
├── pilha/                   1) ESTRUTURA DE DADOS
│   ├── pilha.go             No[T], Pilha[T]: Push, Pop, Peek, IsEmpty, Tamanho, Esvaziar, Exibir
│   └── pilha_test.go
├── editor/                  2) LÓGICA DA APLICAÇÃO
│   ├── acao.go              Acao (inserção ou remoção), Inversa() e String()
│   ├── editor.go            Editor: texto + pilha DESFAZER + pilha REFAZER
│   ├── acao_test.go
│   └── editor_test.go
├── cli/                     3) INTERFACE DE USUÁRIO
│   ├── cli.go               menu, leitura e validação da entrada, demonstração guiada
│   ├── render.go            desenho da tela: texto com régua e as duas pilhas
│   ├── cli_test.go
│   └── render_test.go
└── docs/
    ├── 01-requisitos-funcionais.md
    ├── 02-requisitos-nao-funcionais.md
    └── 03-manual-do-usuario.md
```

O código usa só a biblioteca padrão do Go. Não há nenhuma slice, array, map ou estrutura pronta no código dos três pacotes: a pilha é feita de nós ligados por ponteiros.

## Arquitetura

As três camadas só dependem da camada de baixo. A pilha não sabe que existe um editor, e o editor não sabe que existe um terminal.

```mermaid
flowchart TD
    U(["Usuário no terminal"]) -->|"digita opções"| CLI
    CLI["<b>cli/</b> — interface<br/>menu, validação, tela"] -->|"Inserir, Apagar, Desfazer,<br/>Refazer, TopoDesfazer..."| ED
    ED["<b>editor/</b> — lógica do editor<br/>texto + 2 pilhas de Acao"] -->|"Push, Pop, Peek,<br/>IsEmpty, Exibir"| P
    P["<b>pilha/</b> — estrutura de dados<br/>Pilha[T] feita de nós e ponteiros"]
```

### A pilha: nós e ponteiros

Cada nó guarda um valor e um ponteiro para o nó **logo abaixo**. A pilha guarda só o ponteiro do **topo** (e um contador, para o tamanho também ser O(1)):

```text
topo ──> [ Inserir "!" @9 ] ──> [ Inserir " mundo" @3 ] ──> [ Inserir "Olá" @0 ] ──> nil
           ^ Push e Pop só mexem aqui                              base
```

```go
type No[T any] struct {
	Valor   T
	Proximo *No[T]
}

type Pilha[T any] struct {
	topo    *No[T]
	tamanho int
}
```

| Operação | O que faz | Custo |
|---|---|---|
| `Push(v)` | cria um nó que aponta para o topo atual e passa a ser o topo | O(1) |
| `Pop()` | tira o nó do topo e **devolve o valor**; em pilha vazia devolve `ErrPilhaVazia` | O(1) |
| `Peek()` | devolve o valor do topo **sem remover**; em pilha vazia devolve `ErrPilhaVazia` | O(1) |
| `IsEmpty()` | diz se a pilha está vazia (`topo == nil`) | O(1) |
| `Tamanho()` | quantidade de elementos | O(1) |
| `Esvaziar()` | descarta todos os elementos | O(1) |
| `Exibir()` | mostra os elementos do topo para a base | O(n) |

Numa medição com `go test -bench`, um Push seguido de um Pop levou 23 ns com 10 elementos já empilhados e 37 ns com 100.000: dez mil vezes mais elementos quase não mudam o tempo, porque nenhuma das duas operações percorre a pilha. Os números exatos variam de computador para computador.

### Desfazer e Refazer com duas pilhas

| Ação do usuário | O que acontece nas pilhas |
|---|---|
| Inserir ou apagar (ação nova) | aplica no texto, **Push** em DESFAZER e **esvazia** REFAZER |
| Desfazer | **Pop** em DESFAZER, aplica o efeito contrário, **Push** em REFAZER |
| Refazer | **Pop** em REFAZER, aplica a ação de novo, **Push** em DESFAZER |
| Desfazer ou Refazer com a pilha vazia | mostra uma mensagem de erro; nada muda e o programa continua |

A pilha REFAZER é esvaziada numa ação nova porque o "futuro" que ela guardava deixou de existir, como nos editores de verdade.

Exemplo (é a demonstração guiada, opção 7 do menu):

| Passo | Texto | DESFAZER (topo → base) | REFAZER (topo → base) |
|---|---|---|---|
| inserir "Olá" | `Olá` | "Olá" | vazia |
| inserir " mundo" | `Olá mundo` | " mundo", "Olá" | vazia |
| inserir "!" | `Olá mundo!` | "!", " mundo", "Olá" | vazia |
| desfazer | `Olá mundo` | " mundo", "Olá" | "!" |
| desfazer | `Olá` | "Olá" | " mundo", "!" |
| refazer | `Olá mundo` | " mundo", "Olá" | "!" |
| inserir "?" (ação nova) | `Olá mundo?` | "?", " mundo", "Olá" | **vazia** |
| refazer | `Olá mundo?` | sem mudança | vazia: mensagem de erro |

Cada ação guarda o tipo (inserção ou remoção), a posição e o trecho de texto. Para desfazer, o editor aplica a ação inversa: desfazer uma inserção é apagar o mesmo trecho, e desfazer uma remoção é inserir de volta o trecho apagado.

## Onde está cada coisa no código

| Assunto | Arquivo | Onde |
|---|---|---|
| Nó com valor e ponteiro para o de baixo | `pilha/pilha.go` | `type No[T]` |
| Push, Pop, Peek, IsEmpty, Exibir | `pilha/pilha.go` | métodos de `Pilha[T]` |
| O texto e as duas pilhas | `editor/editor.go` | `type Editor` |
| Ação nova: Push em DESFAZER e esvazia REFAZER | `editor/editor.go` | `registrar` |
| Desfazer (Pop → inverso → Push) | `editor/editor.go` | `Desfazer` |
| Refazer (Pop → reaplica → Push) | `editor/editor.go` | `Refazer` |
| Ação inversa | `editor/acao.go` | `Inversa` |
| Validação do texto digitado | `editor/editor.go` | `ValidarTexto` |
| Menu e leitura da entrada | `cli/cli.go` | `Executar`, `executarOpcao`, `lerLinha` |
| Tela com texto, régua e pilhas | `cli/render.go` | `painelEstado` |
| Demonstração guiada | `cli/cli.go` | `demonstracao` |

## Limitações conhecidas

- O texto é de uma linha só (o Enter confirma a digitação) e não é salvo ao sair.
- Cada ação insere ou apaga no máximo 1000 caracteres.
- O histórico não tem limite de tamanho além da memória do computador.
- Inserir e apagar no texto custam O(n) no tamanho do texto, porque uma string do Go é copiada ao ser alterada; as operações da **pilha** continuam O(1).

## Observação para quem copiar o projeto

O código importa os próprios pacotes pelo caminho do módulo deste repositório (`github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA/trabalho-final-pilha-editor-undo-redo/...`). Se a pasta for movida para outro módulo, troque esse prefixo nos `import` de `main.go`, `cli/` e `editor/`.
