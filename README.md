# Simulador RISC-V em Golang

Simulador didático desenvolvido para a disciplina de Organização de Computadores. Executa 27 instruções de um subconjunto do RV32I e a instrução personalizada `MIN`, totalizando 28. A mesma máquina pode ser usada pela interface desktop ou pelo terminal.

## Como executar

Execute os comandos na raiz do repositório, com **Go 1.22 ou posterior**.

### Interface desktop

A interface usa Fyne e precisa de um compilador C com CGO habilitado. No Windows, siga a configuração do compilador com MSYS2 no [guia oficial do Fyne](https://docs.fyne.io/started/quick/).

```sh
go run .
```

Para compilar, use `go build -o ./bin/simriscv-desktop .` no macOS ou `go build -o ./bin/simriscv-desktop.exe .` no Windows. Os programas de exemplo já vêm embutidos no executável desktop.

### Terminal

```sh
go run ./cmd/simriscv
go run ./cmd/simriscv -programa programs/instrucoes-completas.hex
go run ./cmd/simriscv -help
```

O programa padrão é `programs/instrucoes-iniciais.hex`. Use `-max-passos N` para limitar a execução (padrão de 100), `-video-a-cada N` para definir o intervalo positivo de exibição da VRAM (padrão de 10) e `-entrada TEXTO` para preparar a fila de entrada ASCII. A CLI dispensa as dependências gráficas.

Para compilar a CLI, use `go build -o simriscv ./cmd/simriscv` no macOS ou `go build -o simriscv.exe ./cmd/simriscv` no Windows.

## Como usar a interface

| Controle | O que faz |
|---|---|
| **Seletor de programa** / **Adicionar .hex** | O seletor carrega um programa da lista. Use **Adicionar .hex** para importar um arquivo, adicioná-lo à lista da sessão e selecioná-lo. A interface inicia com **Instruções iniciais**. |
| **Modo claro** / **Modo escuro** | Alterna o tema da interface pelo botão ao lado do título. |
| **Executar** / **Pausar** | Alterna entre a execução contínua e a pausa no ponto atual. A execução também para no fim do programa, em caso de erro ou ao atingir o limite de passos. |
| **Uma instrução** | Executa uma instrução e pausa antes da próxima. Se a execução estiver pausada dentro de uma instrução, conclui a atual. |
| **Uma etapa** | Anima uma etapa e pausa com a última transferência visível. Com a animação desativada, mostra o resultado da etapa imediatamente. |
| **Reiniciar** | Restaura o estado inicial do programa com a configuração atual. O botão fica azul quando a execução termina. |
| **Animar dados** / **Velocidade** | Controla a animação dos sinais e ajusta a velocidade entre 0,25× e 4×. |
| **Decimal** | Alterna a exibição dos valores dos registradores entre hexadecimal e decimal com sinal. |
| **Configurações** | Reúne o limite de passos em **Execução**, o texto inicial em **Entrada (E/S)** e o intervalo e o tratador em **Temporizador**. A entrada e o temporizador ficam disponíveis antes de executar ou após reiniciar. |
| **Memória** | Pausa a execução e exibe até 16 palavras consecutivas a partir de um endereço hexadecimal alinhado. A inspeção preserva a fila de entrada. |
| **Saídas e histórico** | Mostra o texto da VRAM, a saída de E/S, o histórico dos últimos 500 passos e o contexto salvo da última interrupção. |

O quadro destaca o caminho de dados pelo PC, pela ULA, pelos registradores, pela memória e pelo barramento. A legenda identifica as linhas de endereço, dados, controle e interrupção. As conexões dos registradores com a ULA e o comparador seguem trajetos retos.

Com **Animar dados** ativado, os campos dos blocos se atualizam conforme os sinais chegam. As mudanças ficam destacadas em âmbar até o fim da etapa. O painel de acompanhamento mostra a etapa, a instrução e o PC na primeira linha. A linha de transferência mostra origem, destino e valor, com um marcador da mesma cor da seta ativa. **Decimal**, **Zoom** e **Ajustar à janela** ficam na borda inferior do diagrama. Você também pode arrastar o quadro.

As etapas de busca, decodificação, execução, memória/E/S, gravação e atualização do PC são uma visualização didática. Memória/E/S aparece em `LW` e `SW`, e a etapa de interrupção aparece ao entrar ou retornar do tratador. A máquina executa uma instrução por vez.

Em **Passos**, o número à esquerda conta as instruções executadas. A referência à direita permanece em **100**, que é o limite padrão. O limite efetivo pode ser ajustado em **Configurações**.

## Organização e funcionamento

- `main.go` abre a interface desktop.
- `cmd/simriscv` contém a entrada da CLI.
- `internal/ui` implementa a janela, os controles e o diagrama do simulador.
- `internal/ui/board_layout.go` define as posições e o conteúdo dos blocos do quadro.
- `internal/ui/board_routes.go` define as conexões por porta de origem, porta ou junção de destino e pontos de dobra. As curvas são calculadas a partir desses pontos, e os conectores acompanham a posição dos blocos.
- `internal/visual` transforma o estado da máquina em etapas, sinais e animações. O motor visual usa `Iniciar`, `Pausar` e `AvancarEtapa` para controlar a execução e `EstadoVisivel` para expor os valores conforme a chegada dos sinais.
- `internal/loader` lê o arquivo hexadecimal.
- `internal/isa` extrai os campos e decodifica a instrução.
- `internal/machine` implementa CPU, RAM, barramento, VRAM e periféricos de E/S programada.
- `programs` contém os exemplos em hexadecimal.

O arquivo aceita uma palavra de oito dígitos hexadecimais por linha, prefixo `0x` opcional, linhas vazias e comentários com `#`. As palavras são gravadas em little-endian na RAM de 512 KiB.

`Maquina.Passo()` executa uma instrução e `Maquina.ContadorPrograma()` retorna o PC. Na execução normal, o PC avança quatro bytes. Desvios tomados e transições do temporizador podem alterar esse endereço. A execução termina quando o PC chega exatamente ao fim do programa carregado. Um PC fora do trecho em execução produz erro na próxima busca. `x0` permanece zero. Erros de instrução ou acesso são reportados sem avançar o PC. A leitura da porta de entrada consome um caractere quando há dados na fila. O barramento registra a última transferência concluída.

## Instruções disponíveis

O simulador implementa **28 instruções**: as 27 obrigatórias para todos os grupos e `MIN` do grupo 6. É um subconjunto do RV32I, com a operação MIN.

- Aritmética/lógica (10): `ADD SUB SLL SLT SLTU XOR SRL SRA OR AND`.
- Imediatos (9): `ADDI SLTI SLTIU XORI ORI ANDI SLLI SRLI SRAI`.
- Memória (2): `LW SW`.
- Desvios condicionais (6): `BEQ BNE BLT BGE BLTU BGEU`.
- Especial do grupo (1): `MIN`.

`LW` e `SW` acessam palavras de 32 bits e exigem endereços alinhados em quatro bytes. Desvios tomados também exigem destinos alinhados em quatro bytes. Overflow aritmético mantém os 32 bits inferiores. Instruções fora desse conjunto são rejeitadas.

### MIN - instrução especial

`MIN rd, rs1, rs2` grava em rd o menor dos dois valores, interpretados como inteiros de 32 bits **com sinal**. Por exemplo, entre 15 e -3, o resultado é -3. Escritas em x0 são descartadas.

Palavra de máquina: `(rs2 << 20) | (rs1 << 15) | (rd << 7) | 0x0B`.

Exemplo: `MIN x6, x4, x5` corresponde a `0x0052030b`.

## Demonstração

```sh
go run ./cmd/simriscv -programa programs/instrucoes-iniciais.hex
go run ./cmd/simriscv -programa programs/instrucoes-completas.hex
```

O exemplo inicial resulta em x1=5, x2=3 e x3=8, em três passos. O arquivo `instrucoes-completas.hex` demonstra um laço de soma (1+2+3+4+5), armazenamento e leitura de 15 na memória e MIN entre 15 e -3. Ao final, `x3=x4=15` e `x5=x6=0xfffffffd (-3)`, em 22 passos.

O exemplo `memoria.hex` demonstra `LW` e `SW` com deslocamento negativo. Em quatro passos, grava `-7` em RAM[0x100] e recupera esse valor em `x3`.

## Programa de teste de todas as instruções

O arquivo `programs/teste-todas-instrucoes.hex` executa **as 27 instruções obrigatórias e MIN custom-0**. Cada linha contém a palavra de máquina, o PC, a instrução e seu resultado esperado. Os seis desvios são exercitados tanto tomados quanto não tomados, há também um laço com deslocamento negativo e uma tentativa de escrita em x0.

Na raiz do repositório, no Terminal macOS ou no PowerShell Windows:

```sh
go run ./cmd/simriscv -programa programs/teste-todas-instrucoes.hex
```

Resultado esperado: **49 passos**, **PC=0x000000d4**, `x30=6`, `x31=0`, `x24=0` e `x0=0`. MIN coloca -8 (`0xfffffff8`) em x22, SW grava esse valor em RAM[0x400] e LW o recupera em x23. RAM[0x404] recebe 6. Os dados ficam fora dos 212 bytes de código.

`x30` conta os seis pares de desvios verificados e `x31` deve permanecer zero. Compare também os demais resultados com os comentários do arquivo. Na interface desktop, selecione **Todas as instruções** no seletor de programa.

## Barramento e mapa de memória

A CPU acessa os dispositivos pelo barramento, que usa endereços e dados de 32 bits e controle de leitura/escrita. O carregamento do programa, a busca de instruções, LW e SW utilizam esse caminho. O barramento registra a última transferência concluída.

| Faixa | Uso |
|---|---|
| `0x00000 - 0x7ffff` | RAM principal: 512 KiB |
| `0x80000 - 0x8ffff` | VRAM: 64 KiB |
| `0x90000 - 0x9fbff` | Reservada para expansão futura e acessos rejeitados |
| `0x9fc00 - 0x9ffff` | Região de periféricos, somente as portas abaixo estão implementadas |

Os acessos LW/SW exigem alinhamento de quatro bytes. Endereços reservados, portas não implementadas e operações sem permissão geram erro. Para acessar o vetor da VRAM, o barramento subtrai `0x80000` do endereço global.

## VRAM e exibição ASCII

SW escreve quatro bytes em little-endian na VRAM e LW pode lê-los de volta. Cada byte representa um caractere. Por exemplo, `0x00004b4f` grava os bytes `4f 4b 00 00`, formando "OK".

No desktop, consulte **Saídas e histórico → VRAM ASCII**. No terminal, a VRAM é exibida a cada `-video-a-cada N` instruções (padrão de 10) e ao sair da execução, inclusive por erro ou limite de passos, quando houver conteúdo. A visualização preserva ASCII imprimível, tabulações e quebras de linha, omite zeros finais e substitui zeros internos e outros caracteres de controle por espaços.

## E/S programada

Os endereços específicos e bits de estado são convenções do simulador dentro da região de periféricos do enunciado, não instruções adicionais da ISA.

| Porta | Permissão | Comportamento |
|---|---|---|
| `0x9fc00` | Escrita com SW | Envia o byte inferior à fila de saída, os outros 24 bits são descartados |
| `0x9fc04` | Leitura com LW | Retira um byte da fila de entrada e o devolve em 32 bits, retorna zero se vazia |
| `0x9fc08` | Leitura com LW | Estado: bit 0 indica entrada disponível, bit 1 indica saída pronta |
| `0x9fc0c` | Escrita com SW durante interrupção | Retorna ao programa principal, restaurando PC e registradores |

O estado é 3 quando há entrada e 2 quando a fila está vazia. A saída está sempre pronta neste modelo. Consulte o estado para distinguir ausência de entrada de um caractere de valor zero. A saída é consumida e exibida com o prefixo `[E/S]` após cada instrução.

A fila inicial recebe texto ASCII por **Configurações** no desktop ou pela opção `-entrada` no terminal. A entrada é preparada antes de executar o programa. No desktop, a saída acumulada fica em **Saídas e histórico → Saída E/S**.

### Exemplo de VRAM e E/S

```sh
go run ./cmd/simriscv -programa programs/vram-es.hex -entrada A -video-a-cada 10
```

O exemplo termina em 13 passos, com PC `0x34`. Mostra "OK" na VRAM e `[E/S] A`. Resultados: `x1=0x80000`, `x2=x3=0x4b4f`, `x4=0x9fc00`, `x5=3`, `x6=0x41` e `x7=2`.

No desktop, selecione **VRAM e E/S**. O exemplo já carrega `A` na fila de entrada.

O programa lê o estado, mas não aguarda entrada em um laço: tenta ler um caractere uma vez. Se nenhuma entrada for fornecida, retorna zero e a saída é apresentada como espaço. Para exercitar as 28 instruções, use também `teste-todas-instrucoes.hex`.

## Demonstração integrada: mínimo de uma lista

`programs/minimo-lista.hex` inicializa [7,3,9,5] em RAM[0x100–0x10f], percorre os elementos com LW e BNE e calcula o menor com MIN custom-0. Grava o resultado 3 em RAM[0x110] e os bytes ASCII `MIN=3` seguidos de quebra de linha na VRAM por SW. O texto exibido vem da memória, não de uma mensagem fixa do simulador.

```sh
go run ./cmd/simriscv -programa programs/minimo-lista.hex
```

Resultado: **43 passos**, PC final **0x84**, x3=3 e VRAM `MIN=3`. A conversão ASCII desse exemplo atende ao mínimo de um dígito da lista fixa, não é um formatador genérico de inteiros negativos ou de vários dígitos. A instrução MIN continua assinada de 32 bits.

## Interrupção básica por temporizador

No desktop, selecione **Temporizador · mínimo da lista** para carregar o exemplo pronto ou habilite o temporizador em **Configurações**, com um período positivo e um tratador `.hex`. O simulador usa o seguinte protocolo de interrupção por E/S mapeada em memória.

- Na CLI, forneça `-interromper-a-cada N` e `-tratador ARQUIVO.hex` juntos para habilitar a interrupção.
- Rotina na RAM a partir de **0x7f000**, no máximo 1024 palavras (4 KiB). O programa principal não pode sobrepor essa área quando o temporizador está habilitado. Configuração permitida apenas antes da primeira instrução concluída.
- Após N instruções principais concluídas, o controlador ligado ao barramento salva o PC da próxima instrução e os 32 registradores em estado interno e desvia para o tratador. Não há interrupção depois do término do programa.
- O tratador usa as mesmas instruções e o mesmo barramento. O temporizador fica suspenso durante seu atendimento, não há aninhamento.
- **SW em 0x9fc0c**, com qualquer valor, solicita retorno: ao concluir essa instrução, PC e registradores são restaurados. Leituras nessa porta e escritas fora do atendimento geram erro. As alterações na RAM/VRAM e os efeitos de E/S do tratador permanecem.
- Sair do trecho carregado do tratador sem retornar gera erro na próxima busca. Um tratador em laço é limitado por `-max-passos`, que conta instruções principais e do tratador. A cadência de vídeo também conta ambos.

O exemplo `programs/tratador-temporizador.hex` incrementa RAM[0x200] e retorna, usando seis instruções:

```sh
go run ./cmd/simriscv -programa programs/minimo-lista.hex -interromper-a-cada 8 -tratador programs/tratador-temporizador.hex
```

Resultado: **73 passos** (43 principais e 30 do tratador), **cinco interrupções**, `RAM[0x200]=5`, PC final `0x84` e a mesma saída `MIN=3`. A CLI mostra mensagens de entrada e retorno. No desktop, consulte o histórico para localizar essas transições e a aba **Contexto salvo** para ver os registradores e o PC salvos.

## Verificações automatizadas

```sh
go test -count=1 ./...
go vet ./...
```

Esses comandos verificam a compilação e a análise estática após a instalação das dependências gráficas. Para validar o comportamento do simulador, execute os exemplos e compare os resultados com os valores esperados acima.

Para verificar a CLI e o núcleo sem as dependências gráficas, use os comandos abaixo.

```sh
go test ./cmd/... ./internal/isa ./internal/loader ./internal/machine ./internal/visual ./programs
go vet ./cmd/... ./internal/isa ./internal/loader ./internal/machine ./internal/visual ./programs
```

## Feito por 👥

- [Luan](https://github.com/luanfelixcoding)
- [Felipe](https://github.com/Mafra013)
