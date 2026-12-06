# Requisitos Não Funcionais (RNF)

Editor de Texto com Desfazer e Refazer — Trabalho Final de Estrutura de Dados 1 (Pilha / Stack, LIFO).

Restrições e atributos de qualidade do sistema, nas categorias pedidas pelo enunciado: linguagem e tecnologia, desempenho e complexidade, usabilidade, tratamento de erros e portabilidade, mais organização do código e testes. Cada requisito diz como foi verificado.

## Resumo

| RNF | Categoria | Requisito |
|---|---|---|
| RNF01 | Linguagem e tecnologia | Go, só com a biblioteca padrão |
| RNF02 | Linguagem e tecnologia | Pilha implementada à mão, com nós e ponteiros |
| RNF03 | Desempenho e complexidade | Operações da pilha em O(1) |
| RNF04 | Desempenho e complexidade | Custo das operações do editor e da tela |
| RNF05 | Usabilidade | Menu numerado, mensagens claras e estado sempre visível |
| RNF06 | Tratamento de erros | Nenhuma entrada derruba o programa |
| RNF07 | Tratamento de erros | Operação inválida não altera nada |
| RNF08 | Portabilidade | Windows, Linux e macOS, com acentos |
| RNF09 | Organização do código | Três camadas separadas |
| RNF10 | Testes | Suíte automática com cobertura alta |
| RNF11 | Restrições | Limites conhecidos do sistema |

---

## RNF01 — Linguagem Go, só com a biblioteca padrão

O sistema é escrito em **Go**. Não usa nenhuma biblioteca externa: o `go.mod` não tem dependências e só são importados pacotes da biblioteca padrão (`bufio`, `errors`, `fmt`, `io`, `os`, `strconv`, `strings`, `unicode`, `unicode/utf8`; nos testes, também `bytes`, `io`, `math`, `math/rand`, `runtime`, `testing` e `time`).

- **Por que Go:** trabalha com ponteiros de forma explícita, o que deixa a montagem dos nós visível no código, e foi a linguagem das atividades da disciplina.
- **Versão:** o `go.mod` da raiz do repositório declara Go 1.26.5. O código também compila e passa nos testes com a linguagem fixada em Go 1.18, a primeira versão com tipos genéricos.

## RNF02 — Pilha implementada à mão, com nós e ponteiros

A pilha é uma lista de nós ligados por ponteiros. Cada nó (`No[T]`) guarda um valor e um ponteiro para o nó logo abaixo; a pilha (`Pilha[T]`) guarda só o ponteiro do topo e um contador.

- **Restrição:** o código de produção (fora dos arquivos `_test.go`) não usa slices, arrays, maps, `append`, `make`, `container/list` nem qualquer estrutura pronta. Só o topo é acessível: não existe operação que leia ou altere um elemento do meio.
- **Verificação:** busca no código por `[]`, `[N]`, `map[`, `append(`, `make(`, `container/` e `sort.` nos arquivos de produção: nenhuma ocorrência. Um teste percorre a cadeia de nós pelos ponteiros e confere a ordem e o `nil` na base (`TestPilhaEhFormadaPorNosLigadosDoTopoParaABase`).

## RNF03 — Operações da pilha em O(1)

| Operação | Complexidade | Por quê |
|---|---|---|
| Push | O(1) | cria um nó e muda o ponteiro do topo |
| Pop | O(1) | muda o ponteiro do topo para o nó de baixo |
| Peek | O(1) | lê o valor do topo |
| IsEmpty | O(1) | compara o topo com `nil` |
| Tamanho | O(1) | lê o contador mantido por Push e Pop |
| Esvaziar | O(1) | o topo passa a ser `nil`; o coletor de lixo recolhe os nós |
| Exibir | O(n) | percorre os n nós para mostrá-los |

Desfazer e Refazer fazem um Pop e um Push cada, então a parte que mexe nas pilhas também é O(1), qualquer que seja o tamanho do histórico.

- **Memória:** um nó por ação no histórico, com os campos da ação (tipo, posição e o trecho de texto) e um ponteiro.
- **Verificação:**
  - medição com `go test -run '^$' -bench . ./trabalho-final-pilha-editor-undo-redo/pilha`, um Push seguido de um Pop com a pilha já cheia (processador Intel Xeon de 2,3 GHz):

    | Elementos já na pilha | Tempo por Push + Pop |
    |---|---|
    | 10 | 22,9 ns |
    | 1.000 | 28,3 ns |
    | 100.000 | 36,8 ns |

    Com 10.000 vezes mais elementos o tempo quase não muda; a pequena diferença vem do cache do processador, não de percorrer a pilha.
  - o teste `TestMuitosElementosMantemAOrdemEOsCustosConstantes` empilha e desempilha 200.000 elementos com limite de tempo e falharia se Push ou Pop percorressem a pilha (o tempo total ficaria quadrático).

## RNF04 — Custo das operações do editor e da tela

As operações sobre o **texto** custam O(n) no tamanho do texto: uma `string` do Go não pode ser alterada no lugar, então inserir ou apagar cria uma cópia. Desenhar a tela também é O(n) no tamanho do texto e das pilhas.

Para um editor de uma linha, com até 1000 caracteres por ação, esse custo é imperceptível. O requisito de O(1) vale para a estrutura de dados central, a pilha.

## RNF05 — Usabilidade

- Menu numerado de 0 a 9, que diz ao lado de cada opção a operação de pilha envolvida (por exemplo, "Desfazer (Pop de DESFAZER, Push em REFAZER)").
- Depois de cada operação aparecem o texto, as duas pilhas do topo para a base e a próxima ação a desfazer e a refazer (Peek).
- O texto aparece entre barras, para os espaços das pontas ficarem visíveis, com uma **régua de posições** embaixo: o usuário lê ali o número que deve digitar.
- Cada pergunta diz a faixa válida e o valor padrão: "Posição de 0 a 9 (Enter = no fim)". Enter sozinho aceita o padrão.
- As mensagens começam com "OK:" ou "ERRO:", e o erro explica como corrigir ("posição fora do texto: use de 0 a 9").
- Linhas recuadas explicam o que aconteceu nas pilhas ("Push: a ação … foi empilhada em DESFAZER.", "A pilha REFAZER foi esvaziada: …").
- A demonstração guiada (opção 7) explica cada passo antes de executá-lo.
- Ações que apagam trabalho (reiniciar e começar a demonstração com conteúdo) pedem confirmação.
- As pilhas aparecem lado a lado em até 100 colunas; se não couberem, uma sobre a outra. A opção 9 alterna os dois formatos.
- Acentos e emojis contam como um caractere cada, nas posições e nos limites.

**Verificação:** os testes de `cli_test.go` e `render_test.go` conferem as mensagens e o desenho exatos.

## RNF06 — Nenhuma entrada derruba o programa

Nenhum comando pode terminar o programa com erro (o `panic` do Go) por pilha vazia, ponteiro nulo ou entrada inválida.

| Situação | Comportamento |
|---|---|
| Desfazer ou Refazer com a pilha vazia | mensagem de erro; nada muda |
| Pop ou Peek em pilha vazia | devolvem o erro `ErrPilhaVazia`, nunca acessam ponteiro nulo |
| Opção fora de 0 a 9, texto em vez de número, número gigante | mensagem de erro |
| Posição negativa ou além do texto, quantidade menor que 1 ou maior que o restante do texto | mensagem com a faixa válida (contas feitas sem estouro de inteiro) |
| Texto vazio, com mais de 1000 caracteres ou com caracteres de controle (tabulação, ESC, NUL...) | mensagem de erro |
| Bytes que não são UTF-8 válido (por exemplo, um arquivo de entrada salvo em Latin-1) | recusados, com a orientação de salvar o arquivo em UTF-8; não viram "�" no texto |
| Linha enorme (testado com 5 MB) | só os primeiros 8 KB são guardados e o resto é descartado; um teste mede a memória alocada |
| Fim da entrada no meio de uma pergunta (Ctrl+Z / Ctrl+D) | "Entrada encerrada. Até logo!" |
| Enter do Windows (`\r\n`) | tratado como Enter normal |
| Histórico corrompido (não acontece pela interface) | o editor confere o texto antes de alterar, recusa a operação e devolve a ação ao topo da pilha |

**Verificação:** além dos testes de cada caso, `TestEntradasAleatoriasNaoDerrubamNemTravamOPrograma` roda 400 sessões com entradas sorteadas (números absurdos, caracteres de controle, linhas enormes, entrada cortada no meio de um caractere) e falha se aparecer qualquer `panic` ou se o programa travar. Os testes também rodam com o detector de condições de corrida (`go test -race`).

## RNF07 — Operação inválida não altera nada

Toda operação é conferida inteira antes de mexer no texto ou nas pilhas. Se algo estiver errado, o texto, a pilha DESFAZER e a pilha REFAZER ficam exatamente como estavam; em particular, uma ação inválida **não** esvazia o Refazer.

**Verificação:** as tabelas de entradas inválidas de `editor_test.go` comparam texto, tamanho das duas pilhas e topo antes e depois de cada tentativa. Um teste com 5.000 operações sorteadas compara o editor com um modelo independente do histórico.

## RNF08 — Portabilidade

- Roda em **Windows, Linux e macOS** com o mesmo código, sem nada específico de sistema operacional.
- **Verificação:** compilação cruzada bem-sucedida para Windows, Linux e macOS, em processadores x86-64 (amd64) e ARM (arm64).
- Usa só texto simples no terminal: sem cores nem comandos especiais de terminal, que nem todo console entende.
- **Acentos:** a entrada e a saída são UTF-8. No console do Windows, o Go faz a conversão sozinho, então não é preciso mudar a página de código (`chcp 65001`). Se um terminal antigo mostrar caracteres trocados, o Windows Terminal ou o terminal do VS Code resolvem.
- Aceita o Enter do Windows (`\r\n`) e o do Linux e do macOS (`\n`).

## RNF09 — Organização do código em três camadas

| Pacote | Camada | Responsabilidade |
|---|---|---|
| `pilha` | Estrutura de dados | `Pilha[T]` genérica, sem saber para que é usada |
| `editor` | Lógica da aplicação | texto, ações e as regras de Desfazer e Refazer |
| `cli` | Interface de usuário | menu, leitura e validação da entrada, desenho da tela |

- Cada camada só usa a de baixo (`cli` → `editor` → `pilha`). Dá para trocar a interface (por uma gráfica, por exemplo) sem mexer no editor nem na pilha.
- A interface recebe a entrada e a saída como parâmetros (`io.Reader` e `io.Writer`), o que permite testar o programa inteiro com entradas simuladas.
- O código passa no `gofmt` e no `go vet` sem avisos, e todas as funções têm comentários em português.

## RNF10 — Testes automáticos

| Pacote | Testes | Cobertura de instruções |
|---|---|---|
| `pilha` | 14 testes e 3 subtestes | 100% |
| `editor` | 23 testes e 47 subtestes | 98,2% |
| `cli` | 39 testes e 28 subtestes | 99,3% |

O que fica fora da cobertura são só proteções que a interface não consegue acionar (o caso de histórico corrompido, que os testes do editor provocam por dentro) e a função `main`, que só liga a interface ao teclado e à tela.

Comandos (a partir da raiz do repositório):

```bash
go test ./trabalho-final-pilha-editor-undo-redo/...
go test -cover ./trabalho-final-pilha-editor-undo-redo/...
go test -race ./trabalho-final-pilha-editor-undo-redo/...
```

## RNF11 — Limites conhecidos

- O texto tem uma linha só, porque o Enter confirma a digitação.
- Cada ação insere ou apaga no máximo **1000 caracteres**; cada linha digitada guarda no máximo 8 KB.
- O texto e o histórico ficam só na memória e se perdem ao sair.
- O histórico não tem limite além da memória do computador.
- Um "caractere" é um ponto de código Unicode. Um emoji composto (por exemplo, com tom de pele) conta como mais de um.
