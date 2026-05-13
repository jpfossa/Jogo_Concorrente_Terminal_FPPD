# Tower Defense Concorrente em GO

## 🎮 Sobre o Projeto

**Tower Defense Concorrente** é um jogo de defesa de torres implementado em Go, utilizando técnicas avançadas de **programação concorrente** com goroutines e channels. O jogo demonstra conceitos de processamento paralelo e distribuído através de uma arquitetura baseada em entidades autônomas que se comunicam via canais de mensagens.

## 👥 Autores

- João Pedro Fossa
- Lucas Leuck
- Gabriel Kondach
- Antônio Vilela

## 🏫 Informações Acadêmicas

- **Cadeira**: Fundamentos de Processamento Paralelo e Distribuído (98713-04)
- **Turma**: 033 - 2026/1
- **Professor**: Marcelo Veiga Neves

## 🚀 Visão Geral

O projeto implementa um jogo Tower Defense clássico com uma arquitetura concorrente única, onde:

- **Torres** executam em goroutines independentes, disparam automaticamente contra inimigos no alcance
- **Inimigos** executam em goroutines independentes, movem-se pelo caminho e possuem vida
- **Sistema de Estado Central** gerencia o estado global do jogo via snapshots compartilhados
- **Comunicação assíncrona** entre componentes através de channels Go

## 🚀 Início Rápido

### Pré-requisitos
- Go 1.21 ou superior instalado

### Instalação e Execução Rápida
```bash
git clone https://github.com/jpfossa/Jogo_Concorrente_Terminal_FPPD
cd Jogo_Concorrente_Terminal_FPPD
go run ./cmd
```

O jogo iniciará imediatamente no terminal!

## 🎯 Arquitetura Concorrente

### Componentes Principais

#### 1. **Entidades Autônomas**

```
Torre (RunTowerGoroutine)
├─ Dispara a cada 350ms
├─ Monitora estado do jogo via channel
├─ Busca alvo mais próximo do final do caminho
└─ Envia resultado de disparo para processamento central

Inimigo (RunEnemyGoroutine)
├─ Move-se pelo caminho com velocidade configurável
├─ Recebe dano via channel
├─ Atualiza posição e saúde em tempo real
└─ Notifica quando atinge fim do caminho ou morre
```

#### 2. **Game Loop Central**

- Processa eventos de todas as entidades
- Mantém estado global sincronizado
- Coordena spawning de ondas
- Gerencia recursos (ouro, vidas)
- Distribuir snapshots de estado para as torres

#### 3. **Sistema de Comunicação**

```
Channels utilizados:
- commandsCh: Entrada de comandos do usuário
- updatesCh: Atualizações de posição/estado dos inimigos
- shotResultsCh: Resultados de disparos das torres
- stateSnapshotCh: Snapshots do estado global
- shutdownCh: Sincronização de encerramento
```

## 🎮 Mecânicas do Jogo

### Gameplay

- **Posicionar Torres**: Use os comandos para selecionar posições no mapa
- **Gerenciar Recursos**: Ganhe ouro eliminando inimigos
- **Sobreviver Ondas**: Defenda sua base contra ondas progressivamente mais difíceis
- **Ganhar Pontos**: Cada inimigo eliminado contribui para a pontuação

### Recursos

- **Ouro**: Moeda para construir torres (Custo: 50 | Reembolso: 25)
- **Vidas**: Começam com 10, decrescem quando inimigos atingem a base
- **Ondas**: Progressão de dificuldade com mais inimigos
- **Pontuação**: Acumulativo conforme progride no jogo

## ⌨️ Controles do Jogo

| Comando | Ação |
|---------|------|
| `↑↓←→` ou `WASD` | Mover cursor pelo mapa |
| `ESPAÇO` | Construir torre na posição do cursor |
| `D` | Demolir torre (reembolso parcial) |
| `W` | Iniciar próxima onda de inimigos |
| `Q` ou `ESC` | Sair do jogo |

**Dicas de Jogo:**
- Posicione torres estrategicamente no caminho dos inimigos
- Ganhe ouro eliminando inimigos para comprar mais torres
- Cada torre tem alcance limitado - planeje bem!
- Não deixe inimigos atingir sua base

## 📊 Estrutura do Projeto

```
Jogo_Concorrente_Terminal_FPPD/
├── cmd/
│   └── main.go                 # Ponto de entrada do aplicativo
├── internal/
│   ├── game/
│   │   └── game.go            # Game loop principal e lógica de coordenação
│   ├── entities/
│   │   ├── tower.go           # Goroutine autônoma de torre
│   │   ├── enemy.go           # Goroutine autônoma de inimigo
│   │   └── types.go           # Estruturas de dados e tipos
│   ├── ui/
│   │   └── renderer.go        # Renderização em terminal
│   └── input/
│       ├── reader.go          # Leitura de entrada abstrata
│       └── windows.go         # Implementação específica do Windows
├── go.mod                      # Definição do módulo Go
└── README.md                   # Este arquivo
```

## 💻 Conceitos de Concorrência Implementados

### 1. **Goroutines**
- Cada torre e inimigo executam em sua própria goroutine
- Permite paralelismo genuíno e responsividade

### 2. **Channels**
- Comunicação segura entre goroutines
- Sincronização de estado via canais buffered e unbuffered
- Padrão de send/select para não-bloqueante

### 3. **Sincronização**
- `sync.WaitGroup`: Aguarda encerramento de todas as goroutines
- `sync.Once`: Garante que shutdown ocorra apenas uma vez
- Sincronização de shutdown via broadcast channel

### 4. **Padrões de Concorrência**
- **Entidades Autônomas**: Torres e inimigos como atores independentes
- **Observer Pattern**: Snapshots do estado para observadores
- **Producer-Consumer**: Canais entre geradores e consumidores de eventos

## 🔧 Tecnologias Utilizadas

- **Linguagem**: Go 1.21+
- **Concorrência**: Goroutines e Channels
- **Interface**: Terminal (suporte cross-platform)
- **Entrada**: Suporte para Windows e sistemas Unix-like

## 📖 Como Compilar e Executar

### Pré-requisitos
- Go 1.21 ou superior instalado

### Compilação
```bash
go build -o tower-defense ./cmd
```

### Execução
```bash
./tower-defense
```

### Desenvolvimento
```bash
go run ./cmd
```

## 🔧 Troubleshooting

### "Jogo não inicia"
**Solução**: Verifique se Go 1.21+ está instalado
```bash
go version
```

### "Entrada não funciona no Windows"
**Solução**: O jogo requer modo raw terminal no Windows
- Certifique-se de usar **Windows 10 ou superior**
- Alguns terminais como ConEmu podem ter problemas
- Tente usar Windows Terminal ou PowerShell padrão

### "Jogo muito lento/responsivo"
**Possíveis causas**:
- Terminal redimensionado demais (recomendado: ~80x25)
- Muitas goroutines em background
- **Solução**: Reinicie o jogo

### "Torres não disparam"
**Verificações**:
- Inimigos estão no alcance da torre?
- Há ouro suficiente? (Não é necessário para disparo, apenas construção)
- Inimigos têm saúde > 0?

## 🎓 Aprendizados de Programação Paralela

Este projeto demonstra:

1. **Paralelismo Real**: Múltiplas entidades executando simultaneamente
2. **Comunicação entre Processos**: Via channels em vez de locks compartilhados
3. **Coordenação de Estado**: Sincronização sem deadlock
4. **Escalabilidade**: Adicionar mais torres/inimigos não requer mudanças na arquitetura
5. **Tratamento de Sincronização**: Graceful shutdown com broadcast pattern

## 📝 Notas sobre o Desenvolvimento

- Arquitetura totalmente baseada em concorrência
- Sem compartilhamento direto de memória entre entidades
- Comunicação exclusivamente via channels
- Game loop centralizado para coordenação
- Pronto para extensão (novos tipos de torres, inimigos, mapas)

## 🤝 Contribuições

Este é um projeto acadêmico desenvolvido como parte da disciplina de Fundamentos de Processamento Paralelo e Distribuído.

---

**Versão**: 1.0  
**Última atualização**: 2026/1  
**Status**: Completo e Funcional
