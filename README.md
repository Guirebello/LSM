# LSM - Script Manager

Um gerenciador de scripts bash com interface TUI (Terminal User Interface) construído com Go e Bubbletea.

## Funcionalidades

- 📋 **Lista de Scripts**: Visualize todos os scripts bash disponíveis no diretório `./scripts`
- 🖥️ **Terminais Múltiplos**: Execute vários scripts simultaneamente em terminais separados
- 📑 **Sistema de Abas**: Navegue entre diferentes terminais ativos
- ⚡ **Output em Tempo Real**: Veja o output dos scripts conforme são executados
- 🎮 **Controles Intuitivos**: Interface fácil de usar com controles de teclado

## Instalação

```bash
# Clone o repositório
git clone <seu-repositorio>
cd LSM

# Instale as dependências
go mod tidy

# Compile a aplicação
go build -o lsm .
```

## Uso

### Executar a aplicação

```bash
./lsm
```

### Adicionar Scripts

1. Coloque seus scripts bash no diretório `./scripts/`
2. Certifique-se de que os scripts têm permissão de execução:
   ```bash
   chmod +x scripts/*.sh
   ```

### Controles

| Tecla | Ação |
|-------|------|
| `↑/↓` | Navegar na lista de scripts |
| `Enter` | Executar script selecionado |
| `Tab` | Próxima aba de terminal |
| `Shift+Tab` | Aba anterior de terminal |
| `Ctrl+W` | Fechar aba atual |
| `Ctrl+R` | Reiniciar script da aba atual |
| `Ctrl+X` | Parar script da aba atual |
| `q` | Sair da aplicação |

## Layout da Interface

```
┌─────────────────┬──────────────────────────────────────┐
│ Scripts         │ Terminal: script1.sh [Running]       │
│                 ├──────────────────────────────────────┤
│ > script1.sh    │                                      │
│   script2.sh    │ Output do terminal aqui...           │
│   deploy.sh     │ Mostrando em tempo real              │
│   build.sh      │                                      │
│                 │                                      │
│                 │                                      │
│                 │                                      │
└─────────────────┴──────────────────────────────────────┘
[1: script1.sh] [2: script2.sh]  | q: sair | Enter: executar
```

## Estrutura do Projeto

```
LSM/
├── main.go                    # Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go         # Configuração e gerenciamento de scripts
│   ├── terminal/
│   │   └── terminal.go       # Gerenciamento de processos bash
│   └── ui/
│       ├── model.go          # Modelo principal do Bubbletea
│       ├── scriptlist.go     # Componente de lista de scripts
│       └── terminalview.go   # Componente de visualização de terminais
├── scripts/                  # Diretório para seus scripts bash
│   ├── hello.sh
│   ├── build.sh
│   └── deploy.sh
└── README.md
```

## Scripts de Exemplo

A aplicação vem com alguns scripts de exemplo:

- **hello.sh**: Script simples que mostra informações do sistema
- **build.sh**: Simula um processo de build
- **deploy.sh**: Simula um processo de deploy

## Desenvolvimento

### Dependências

- Go 1.25.2+
- github.com/charmbracelet/bubbletea
- github.com/charmbracelet/bubbles
- github.com/charmbracelet/lipgloss

### Arquitetura

A aplicação segue o padrão Elm Architecture usado pelo Bubbletea:

1. **Model**: Estado da aplicação
2. **Update**: Função que processa mensagens e atualiza o estado
3. **View**: Função que renderiza a interface
4. **Init**: Função de inicialização

### Componentes Principais

- **ScriptList**: Gerencia a lista de scripts disponíveis
- **TerminalView**: Gerencia múltiplos terminais em abas
- **Terminal**: Representa um processo bash individual
- **Config**: Gerencia configurações e carregamento de scripts

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

