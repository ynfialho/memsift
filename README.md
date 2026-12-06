<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img src="assets/logo-light.svg" alt="memsift" width="400">
  </picture>
</p>

# memsift

Plugin do Claude Code que cura o auto memory nativo.
Lê as memórias novas de cada repositório, decide o escopo de cada aprendizado e move o arquivo para o lugar nativo certo (memória do projeto, regra, skill).
Sem banco, servidor ou modelo próprio: o raciocínio é do Claude da sua sessão e as escritas são do executável `curador`.

## Instalação

macOS e Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/ynfialho/memsift/main/install.sh | bash
```

Windows (PowerShell):

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/ynfialho/memsift/main/install.ps1)))
```

Os scripts baixam o `curador` da última release, conferem o SHA-256 com o `checksums.txt` (abortam se não bater), instalam o binário e, se o `claude` estiver no `PATH`, adicionam o marketplace e instalam o plugin.

| Variável | Para quê | Padrão |
|---|---|---|
| `MEMSIFT_VERSION` | versão a instalar (`v1.0.0` ou `1.0.0`) | última release |
| `MEMSIFT_BIN_DIR` | pasta do binário | `~/.local/bin` (Windows: `%LOCALAPPDATA%\memsift\bin`) |
| `MEMSIFT_BASE_URL` | de onde baixar os arquivos da release | GitHub Releases |

Caminho manual (precisa de Go):

```bash
go install github.com/ynfialho/memsift/cmd/curador@latest
claude plugin marketplace add ynfialho/memsift
claude plugin install memsift@memsift --scope user
```

Na próxima sessão do Claude Code, rode `/memsift:curar-memoria`.

## Os seis níveis

| Nível | Quando | Para onde vai |
|---|---|---|
| Descartar | não serve mais (efêmero, errado, repetido) | sai do auto memory; fica só no backup |
| Repositório | vale para o repositório todo (padrão) | continua no auto memory do projeto |
| Parte do repositório | vale para alguns arquivos ou pastas | `<repo>/.claude/rules/pessoal/<slug>.md` com `paths`, fora do git via `.git/info/exclude` |
| Situação parecida | vale em qualquer projeto com arquivos parecidos (visto em 2+ repositórios) | `~/.claude/rules/memsift-<slug>.md` com `paths` |
| Skill | é um procedimento que se repete (visto em 2+ repositórios) | `~/.claude/skills/<slug>/SKILL.md` |
| Global | vale sempre, em qualquer projeto | `~/.claude/rules/memsift-global-<slug>.md` |

Situação parecida, skill e global saem do repositório para o seu usuário: o memsift só aplica com a sua confirmação.

## Comandos

| Comando | O que faz |
|---|---|
| `/memsift:curar-memoria` | cura as memórias novas do repositório atual |
| `/memsift:memoria-escopos` | lista o que foi curado, onde está, e desfaz decisões |
| `/memsift:memoria-promover` | promove ideias que apareceram em vários repositórios |

As skills só rodam quando você pede. Ao abrir uma sessão, o plugin avisa quando há memórias esperando curadoria.

## O que fica onde

- Memórias e regras curadas: nos locais nativos do Claude Code da tabela acima.
- Estado do plugin (fila, registro de decisões, backups para desfazer): `~/.claude/plugins/data/<id>/`.
- Executável: `~/.local/bin/curador` (Windows: `%LOCALAPPDATA%\memsift\bin\curador.exe`).

## Desinstalação

```bash
claude plugin uninstall memsift
rm ~/.local/bin/curador
```

As memórias, regras e skills curadas ficam onde estão. O estado do plugin (registro e backups) é apagado, a menos que você use `claude plugin uninstall memsift --keep-data`.

## Privacidade

Tudo roda localmente. O memsift não envia nada para a rede: o `curador` só lê e grava arquivos na sua máquina, e a curadoria acontece na sua própria sessão do Claude Code. Antes de escrever fora do auto memory, o `curador` procura segredos no texto e recusa a escrita se achar.

## Licença

MIT
