# Manual do Usuário

Editor de Texto com Desfazer e Refazer — Trabalho Final de Estrutura de Dados 1 (Pilha / Stack, LIFO).

O programa é um editor de texto de uma linha, usado pelo terminal. Você insere e apaga trechos do texto, e cada uma dessas ações pode ser **desfeita** e **refeita**, como o Ctrl+Z e o Ctrl+Y de um editor comum. A tela mostra o tempo todo o texto e as duas pilhas que guardam o histórico, para dar para ver a estrutura de dados funcionando.

## Sumário

1. [Instalar o Go](#1-instalar-o-go)
2. [Obter o projeto](#2-obter-o-projeto)
3. [Executar o programa](#3-executar-o-programa)
4. [Entendendo a tela](#4-entendendo-a-tela)
5. [Usando cada opção do menu](#5-usando-cada-opção-do-menu)
6. [Exemplo completo: a demonstração guiada](#6-exemplo-completo-a-demonstração-guiada)
7. [Mensagens de erro](#7-mensagens-de-erro)
8. [Dúvidas frequentes](#8-dúvidas-frequentes)
9. [Rodar os testes automáticos](#9-rodar-os-testes-automáticos)

Os exemplos deste manual são saídas reais do programa. O que aparece depois de cada pergunta (como `Escolha uma opção: 1`) é o que foi digitado. Para encurtar, o menu foi omitido dos exemplos depois da primeira vez.

---

## 1. Instalar o Go

O programa é escrito em Go e roda com o comando `go`.

1. Baixe o instalador em [go.dev/dl](https://go.dev/dl/):
   - **Windows:** o arquivo `.msi`. Execute e avance até o fim.
   - **macOS:** o arquivo `.pkg` (ou, com o Homebrew, `brew install go`).
   - **Linux:** siga as instruções de [go.dev/doc/install](https://go.dev/doc/install) ou use o gerenciador de pacotes da sua distribuição.
2. **Feche e abra de novo** o terminal, para ele reconhecer o comando novo.
3. Confira a instalação:

   ```bash
   go version
   ```

   Deve aparecer algo como `go version go1.26.5 windows/amd64`.

O repositório pede o **Go 1.26.5**. Se o seu Go for mais antigo (a partir do 1.21), não precisa reinstalar: na primeira execução o próprio `go` baixa a versão certa e mostra `go: downloading go1.26.5`.

## 2. Obter o projeto

Com o Git instalado:

```bash
git clone https://github.com/Retrowhisper35/ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA.git
cd ESW415-ESTRUTURA-DE-DADOS-I-ESW415A-PA-JOAO-PEDRO-DA-SILVA-VIEIRA
```

Sem o Git: na página do repositório no GitHub, clique em **Code → Download ZIP**, extraia o arquivo e abra um terminal dentro da pasta extraída.

## 3. Executar o programa

Na **pasta raiz do repositório**:

```bash
go run ./trabalho-final-pilha-editor-undo-redo
```

Ou, de **dentro da pasta do projeto**:

```bash
cd trabalho-final-pilha-editor-undo-redo
go run .
```

No VS Code: abra a pasta do repositório (**Arquivo → Abrir Pasta**), abra um terminal (**Terminal → Novo Terminal**) e digite o primeiro comando acima.

Para gerar um executável e rodar sem o `go run`, dentro da pasta do projeto:

```bash
# Windows
go build -o editor-undo-redo.exe .
.\editor-undo-redo.exe

# Linux e macOS
go build -o editor-undo-redo .
./editor-undo-redo
```

## 4. Entendendo a tela

Ao abrir, o programa mostra o estado inicial e o menu:

```text
==================================================================
  EDITOR DE TEXTO COM DESFAZER / REFAZER  -  Pilha (LIFO)
  Trabalho Final de Estrutura de Dados 1
==================================================================
------------------------------------------------------------------
TEXTO (0 caracteres):
  (texto vazio)
------------------------------------------------------------------
  PILHA DESFAZER (0)  |  PILHA REFAZER (0)
  (pilha vazia)       |  (pilha vazia)
------------------------------------------------------------------
  Próxima a desfazer (Peek): nenhuma (pilha vazia)
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------

==================== MENU ====================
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
Escolha uma opção:
```

Depois de algumas ações, o painel de estado fica assim:

```text
------------------------------------------------------------------
TEXTO (10 caracteres):
  |Olá mundo!|
   0123456789
------------------------------------------------------------------
  PILHA DESFAZER (2)                |  PILHA REFAZER (0)
  [2] Inserir " mundo" @3  <- topo  |  (pilha vazia)
  [1] Inserir "Olá!" @0  <- base    |
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir " mundo" @3
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------
```

| Parte da tela | O que mostra |
|---|---|
| `TEXTO (10 caracteres):` | quantos caracteres o texto tem |
| `\|Olá mundo!\|` | o texto, entre barras para dar para ver espaços no começo e no fim |
| `0123456789` | a **régua**: o número embaixo de cada caractere é a posição dele. Textos com mais de 10 caracteres ganham uma linha a mais com as dezenas (`0`, `1`, `2`...). A régua aparece até 60 caracteres. |
| `PILHA DESFAZER (2)` | a pilha de ações que podem ser desfeitas, com a quantidade |
| `PILHA REFAZER (0)` | a pilha de ações desfeitas que podem ser refeitas |
| `[2] Inserir " mundo" @3  <- topo` | uma ação na pilha: o número é a ordem de chegada (1 = a mais antiga), depois o tipo, o trecho entre aspas e a posição depois do `@`. As pilhas são mostradas **do topo para a base**. |
| `Próxima a desfazer (Peek)` | a ação do topo da pilha DESFAZER: é ela que sai se você escolher Desfazer |
| `Próxima a refazer (Peek)` | a ação do topo da pilha REFAZER |

Os resultados das operações começam com **`OK:`** (deu certo) ou **`ERRO:`** (nada foi alterado). As linhas recuadas logo abaixo contam o que aconteceu nas pilhas.

**Posições:** a primeira posição é **0**. Para inserir no começo, use 0; para inserir no fim, aperte Enter. Acentos e emojis contam como um caractere cada.

## 5. Usando cada opção do menu

Digite o número da opção e aperte **Enter**.

### 5.1 Opção 1 — Inserir texto

1. Digite `1`.
2. Digite o texto a inserir (até 1000 caracteres) e aperte Enter. Espaços no começo e no fim fazem parte do texto.
3. Digite a posição onde o texto entra, olhando a régua, ou aperte Enter para inserir no fim.

A ação é empilhada na pilha DESFAZER (**Push**). Exemplo: inserir "Olá!" e depois " mundo" entre o "á" e o "!" (posição 3):

```text
Escolha uma opção: 1
Texto a inserir (até 1000 caracteres): Olá!
Posição de 0 a 0 (Enter = no fim):
OK: texto inserido na posição 0.
    Push: a ação Inserir "Olá!" @0 foi empilhada em DESFAZER.
------------------------------------------------------------------
TEXTO (4 caracteres):
  |Olá!|
   0123
------------------------------------------------------------------
  PILHA DESFAZER (1)                     |  PILHA REFAZER (0)
  [1] Inserir "Olá!" @0  <- topo e base  |  (pilha vazia)
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir "Olá!" @0
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------

Escolha uma opção: 1
Texto a inserir (até 1000 caracteres):  mundo
Posição de 0 a 4 (Enter = no fim): 3
OK: texto inserido na posição 3.
    Push: a ação Inserir " mundo" @3 foi empilhada em DESFAZER.
------------------------------------------------------------------
TEXTO (10 caracteres):
  |Olá mundo!|
   0123456789
------------------------------------------------------------------
  PILHA DESFAZER (2)                |  PILHA REFAZER (0)
  [2] Inserir " mundo" @3  <- topo  |  (pilha vazia)
  [1] Inserir "Olá!" @0  <- base    |
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir " mundo" @3
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------
```

### 5.2 Opção 2 — Apagar trecho

1. Digite `2`.
2. Digite quantos caracteres apagar, ou aperte Enter para apagar 1.
3. Digite a posição do primeiro caractere a apagar, ou aperte Enter para apagar os últimos caracteres do texto.

A ação é empilhada na pilha DESFAZER com o trecho apagado, para poder ser desfeita depois. Exemplo: com o texto "Olá mundo!", apagar os 6 caracteres de " mundo", que começam na posição 3:

```text
Escolha uma opção: 2
Quantos caracteres apagar? (Enter = 1): 6
Posição inicial, de 0 a 9 (Enter = 4): 3
OK: trecho apagado (6 caracteres, a partir da posição 3).
    Push: a ação Apagar " mundo" @3 foi empilhada em DESFAZER.
------------------------------------------------------------------
TEXTO (4 caracteres):
  |Olá!|
   0123
------------------------------------------------------------------
  PILHA DESFAZER (2)                    |  PILHA REFAZER (0)
  [2] Apagar " mundo" @3  <- topo       |  (pilha vazia)
  [1] Inserir "Olá mundo!" @0  <- base  |
------------------------------------------------------------------
  Próxima a desfazer (Peek): Apagar " mundo" @3
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------
```

### 5.3 Opção 3 — Desfazer

Desfaz a ação mais recente: ela sai do topo da pilha DESFAZER (**Pop**), o efeito dela é revertido no texto e ela vai para o topo da pilha REFAZER (**Push**). Desfazer uma inserção apaga o trecho inserido; desfazer uma remoção põe o trecho de volta.

Escolhendo Desfazer várias vezes, as ações saem da mais recente para a mais antiga (LIFO). Exemplo, depois de inserir "Olá":

```text
Escolha uma opção: 3
OK: ação desfeita: Inserir "Olá" @0.
    Pop em DESFAZER, efeito revertido, Push em REFAZER.
------------------------------------------------------------------
TEXTO (0 caracteres):
  (texto vazio)
------------------------------------------------------------------
  PILHA DESFAZER (0)  |  PILHA REFAZER (1)
  (pilha vazia)       |  [1] Inserir "Olá" @0  <- topo e base
------------------------------------------------------------------
  Próxima a desfazer (Peek): nenhuma (pilha vazia)
  Próxima a refazer  (Peek): Inserir "Olá" @0
------------------------------------------------------------------
```

Se não houver nada para desfazer, o programa avisa e continua:

```text
Escolha uma opção: 3
ERRO: não há nenhuma ação para desfazer.
    A pilha DESFAZER está vazia (IsEmpty = sim); nada foi alterado.
```

### 5.4 Opção 4 — Refazer

Refaz a última ação desfeita: ela sai do topo da pilha REFAZER (**Pop**), é aplicada de novo no texto e volta para a pilha DESFAZER (**Push**). Continuando o exemplo anterior:

```text
Escolha uma opção: 4
OK: ação refeita: Inserir "Olá" @0.
    Pop em REFAZER, efeito reaplicado, Push em DESFAZER.
------------------------------------------------------------------
TEXTO (3 caracteres):
  |Olá|
   012
------------------------------------------------------------------
  PILHA DESFAZER (1)                    |  PILHA REFAZER (0)
  [1] Inserir "Olá" @0  <- topo e base  |  (pilha vazia)
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir "Olá" @0
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------

Escolha uma opção: 4
ERRO: não há nenhuma ação para refazer.
    A pilha REFAZER está vazia (IsEmpty = sim); nada foi alterado.
```

> **Atenção: ação nova apaga o Refazer.** Se você desfizer ações e depois inserir ou apagar algo, a pilha REFAZER é esvaziada, porque aquelas ações desfeitas não fazem mais sentido depois da mudança. É assim em qualquer editor. O programa avisa quando isso acontece:
>
> ```text
> Escolha uma opção: 1
> Texto a inserir (até 1000 caracteres): ?
> Posição de 0 a 3 (Enter = no fim):
> OK: texto inserido na posição 3.
>     Push: a ação Inserir "?" @3 foi empilhada em DESFAZER.
>     A pilha REFAZER foi esvaziada: 1 ação desfeita não pode mais ser refeita.
> ```

### 5.5 Opção 5 — Consultar topos

Mostra, **sem remover nada**, se cada pilha está vazia (**IsEmpty**) e qual ação está no topo dela (**Peek**). Exemplo, depois de inserir "Olá" e "!" e desfazer o "!":

```text
Escolha uma opção: 5
Consulta às pilhas (somente leitura, nada é removido):
  DESFAZER  IsEmpty: não | Peek: Inserir "Olá" @0
  REFAZER   IsEmpty: não | Peek: Inserir "!" @3
```

### 5.6 Opção 6 — Ver estado atual

Mostra de novo o painel com o texto e as duas pilhas, sem mudar nada. É útil quando o painel já saiu da tela.

### 5.7 Opção 7 — Demonstração guiada

Executa o exemplo "Olá", " mundo", "!" em 8 passos, explicando cada um antes. Aperte Enter para executar cada passo. Veja a [seção 6](#6-exemplo-completo-a-demonstração-guiada).

Se o editor já tiver texto ou histórico, o programa pergunta antes, porque a demonstração começa do zero:

```text
A demonstração reinicia o editor (texto e pilhas). Continuar? (s/n):
```

### 5.8 Opção 8 — Reiniciar o editor

Apaga o texto e esvazia as duas pilhas, depois de você confirmar com `s` (ou `sim`). Com `n` (ou `não`), nada muda.

```text
Escolha uma opção: 8
Isto apaga o texto e esvazia as duas pilhas. Confirmar? (s/n): n
Reinício cancelado.

Escolha uma opção: 8
Isto apaga o texto e esvazia as duas pilhas. Confirmar? (s/n): s
OK: editor reiniciado (texto vazio e pilhas vazias).
```

### 5.9 Opção 9 — Alternar layout das pilhas

Alterna entre as pilhas lado a lado (o padrão) e uma sobre a outra, que cabe melhor em janelas estreitas. Se as ações forem largas demais para ficar lado a lado, o programa já mostra uma sobre a outra.

```text
Escolha uma opção: 9
Layout das pilhas: vertical.
------------------------------------------------------------------
TEXTO (3 caracteres):
  |Olá|
   012
------------------------------------------------------------------
  PILHA DESFAZER (1)
  [1] Inserir "Olá" @0  <- topo e base

  PILHA REFAZER (0)
  (pilha vazia)
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir "Olá" @0
  Próxima a refazer  (Peek): nenhuma (pilha vazia)
------------------------------------------------------------------
```

### 5.10 Opção 0 — Sair

Encerra o programa com `Até logo!`. O texto não é salvo.

## 6. Exemplo completo: a demonstração guiada

A opção 7 mostra, passo a passo, como as duas pilhas resolvem o Desfazer e o Refazer:

| Passo | O que acontece | Texto depois | DESFAZER (topo → base) | REFAZER (topo → base) |
|---|---|---|---|---|
| 1 | inserir "Olá" | `Olá` | "Olá" | vazia |
| 2 | inserir " mundo" | `Olá mundo` | " mundo", "Olá" | vazia |
| 3 | inserir "!" | `Olá mundo!` | "!", " mundo", "Olá" | vazia |
| 4 | desfazer: sai o "!" | `Olá mundo` | " mundo", "Olá" | "!" |
| 5 | desfazer: sai o " mundo" | `Olá` | "Olá" | " mundo", "!" |
| 6 | refazer: volta primeiro o " mundo" | `Olá mundo` | " mundo", "Olá" | "!" |
| 7 | ação nova: inserir "?" | `Olá mundo?` | "?", " mundo", "Olá" | vazia (foi esvaziada) |
| 8 | refazer com a pilha vazia | `Olá mundo?` | sem mudança | vazia: aparece um erro |

Trecho real da demonstração (passos 5 e 6):

```text
Passo 5/8: Desfazer de novo: sai " mundo" e vai para cima do "!" em REFAZER.
Pressione Enter para executar este passo...
OK: ação desfeita: Inserir " mundo" @3.
    Pop em DESFAZER, efeito revertido, Push em REFAZER.
------------------------------------------------------------------
TEXTO (3 caracteres):
  |Olá|
   012
------------------------------------------------------------------
  PILHA DESFAZER (1)                    |  PILHA REFAZER (2)
  [1] Inserir "Olá" @0  <- topo e base  |  [2] Inserir " mundo" @3  <- topo
                                        |  [1] Inserir "!" @9  <- base
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir "Olá" @0
  Próxima a refazer  (Peek): Inserir " mundo" @3
------------------------------------------------------------------

Passo 6/8: Refazer: Pop em REFAZER devolve primeiro " mundo", o último que foi desfeito (LIFO).
Pressione Enter para executar este passo...
OK: ação refeita: Inserir " mundo" @3.
    Pop em REFAZER, efeito reaplicado, Push em DESFAZER.
------------------------------------------------------------------
TEXTO (9 caracteres):
  |Olá mundo|
   012345678
------------------------------------------------------------------
  PILHA DESFAZER (2)                |  PILHA REFAZER (1)
  [2] Inserir " mundo" @3  <- topo  |  [1] Inserir "!" @9  <- topo e base
  [1] Inserir "Olá" @0  <- base     |
------------------------------------------------------------------
  Próxima a desfazer (Peek): Inserir " mundo" @3
  Próxima a refazer  (Peek): Inserir "!" @9
------------------------------------------------------------------
```

Ao terminar, o editor fica com o estado do passo 8 e você pode continuar usando as outras opções.

## 7. Mensagens de erro

Toda mensagem de erro começa com `ERRO:`. Quando aparece um erro, **nada foi alterado**: o texto e as duas pilhas continuam como estavam, e o programa volta ao menu.

Exemplo de várias tentativas erradas seguidas (os painéis de estado foram omitidos):

```text
Escolha uma opção: x
ERRO: opção inválida "x". Digite um número de 0 a 9.
Escolha uma opção: 2
ERRO: o texto está vazio: não há o que apagar.
Escolha uma opção: 1
Texto a inserir (até 1000 caracteres): Oi
Posição de 0 a 0 (Enter = no fim): 7
ERRO: posição fora do texto: use de 0 a 0.
Escolha uma opção: 2
Quantos caracteres apagar? (Enter = 1): abc
ERRO: "abc" não é um número inteiro.
```

| Mensagem | Causa | O que fazer |
|---|---|---|
| `digite o número de uma opção do menu.` | apertou Enter sem digitar nada no menu | digite um número de 0 a 9 |
| `opção inválida "x". Digite um número de 0 a 9.` | opção que não existe | digite um número de 0 a 9 |
| `o texto não pode ser vazio.` | apertou Enter sem digitar o texto a inserir | digite pelo menos um caractere |
| `texto longo demais: no máximo 1000 caracteres por ação.` | texto com mais de 1000 caracteres | insira em partes |
| `o texto tem caracteres inválidos: tabulação, escape e outros caracteres de controle não são aceitos.` | o texto tem Tab ou outro caractere de controle | digite sem esses caracteres |
| `o texto tem caracteres inválidos: não está em UTF-8 (...)` | a entrada veio de um arquivo salvo em outra codificação | salve o arquivo como UTF-8 |
| `"abc" não é um número inteiro.` | digitou algo que não é número onde se pedia um número | digite só o número, como `3` |
| `posição fora do texto: use de 0 a N.` | posição negativa ou depois do texto | use uma posição da faixa indicada (veja a régua) |
| `quantidade inválida: informe pelo menos 1 caractere.` | quantidade 0 ou negativa para apagar | digite 1 ou mais |
| `o trecho passa do fim do texto: a partir da posição P restam só N caracteres.` | pediu para apagar mais caracteres do que existem a partir da posição | diminua a quantidade ou mude a posição |
| `o texto está vazio: não há o que apagar.` | escolheu Apagar com o texto vazio | insira algo primeiro |
| `não há nenhuma ação para desfazer.` | escolheu Desfazer com a pilha DESFAZER vazia | não há o que desfazer |
| `não há nenhuma ação para refazer.` | escolheu Refazer com a pilha REFAZER vazia (ou depois de uma ação nova) | não há o que refazer |
| `resposta inválida "...". Operação cancelada.` | respondeu algo diferente de s/n numa confirmação | escolha a opção de novo e responda `s` ou `n` |

Se a mensagem repetir algo muito longo que você digitou, ela mostra só os primeiros 30 caracteres e diz quantos faltaram, por exemplo `(+70 caracteres)`.

## 8. Dúvidas frequentes

**A primeira posição é 0 ou 1?**
É 0. Olhe a régua embaixo do texto: o número embaixo de cada caractere é a posição dele.

**Como insiro no fim do texto?**
Na pergunta da posição, aperte Enter sem digitar nada.

**Por que o texto aparece entre barras?**
Para mostrar espaços no começo e no fim. Em `| mundo|`, o texto começa com um espaço.

**Desfiz uma ação, fiz outra coisa e o Refazer sumiu. É erro?**
Não. Uma ação nova esvazia a pilha REFAZER, como em qualquer editor (veja a [seção 5.4](#54-opção-4--refazer)).

**Os acentos aparecem trocados no Windows.**
Use o Windows Terminal ou o terminal do VS Code. O programa trabalha em UTF-8 e o Go converte os acentos para o console do Windows sozinho, sem precisar do `chcp 65001`.

**Dá para ter um texto com várias linhas?**
Não: o Enter confirma a digitação, então o texto tem uma linha só.

**O texto é salvo quando saio?**
Não. O texto e o histórico ficam só na memória enquanto o programa está aberto.

**Como interrompo o programa?**
Pela opção 0. Também dá para encerrar a entrada com **Ctrl+Z e Enter** no começo de uma linha (Windows) ou **Ctrl+D** (Linux e macOS): o programa mostra `Entrada encerrada. Até logo!`. O **Ctrl+C** fecha na hora, como em qualquer programa de terminal.

**Posso mandar os comandos de um arquivo?**
Pode. Cada linha do arquivo é uma resposta, na ordem em que o programa pergunta, e o arquivo precisa estar em UTF-8. No Prompt de Comando (cmd), no Git Bash, no Linux e no macOS:

```bash
go run ./trabalho-final-pilha-editor-undo-redo < comandos.txt
```

O PowerShell não aceita o `<`; use o Prompt de Comando para isso.

## 9. Rodar os testes automáticos

Da raiz do repositório:

```bash
go test ./trabalho-final-pilha-editor-undo-redo/...
```

Se tudo estiver certo, aparece uma linha `ok` para cada pacote:

```text
ok   .../trabalho-final-pilha-editor-undo-redo/cli      0.1s
ok   .../trabalho-final-pilha-editor-undo-redo/editor   0.01s
ok   .../trabalho-final-pilha-editor-undo-redo/pilha    0.01s
```

Para ver cada teste pelo nome, acrescente `-v`. Para ver a cobertura, `-cover`.
