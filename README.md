# SKYLINE ENGINE — SKYLINE GAMES STUDIOS

Engine de luta 2D para Android, inspirada no Ikemen GO. Este repositório ainda está no começo.

## Status honesto

| Parte | Estado |
|---|---|
| Parser de `.def` (INI: seções, chaves, comentários `;`) | Feito e testado |
| Parser de `.air` (ações, quadros, flip, LoopStart, Clsn1/Clsn2 e Clsn*Default) | Feito e testado |
| Carregador de personagem por pasta (`Load`) com avisos de arquivo ausente/não interpretado | Feito e testado |
| CLI `skyline inspect <pasta>` | Feito (roda no desktop) |
| Parser `.cmd`, `.cns`, `.st`, `.snd` | **Não feito** (arquivos são reconhecidos, não interpretados) |
| Decodificador `.sff` (sprites binários) | **Não feito** |
| Renderer 2D, colisão, combate, rounds, UI, áudio | **Não feito** |
| Controles touch, teclado/mouse/Bluetooth | **Não feito** |
| APK instalável | **Não feito** |

Nada aqui é compatibilidade MUGEN/Ikemen completa. Hoje a engine lê os formatos de texto e reporta o que ainda não entende.

## Compilar e testar (desktop)

Precisa de Go 1.22 ou mais novo. Não tem dependências externas.

```
go vet ./...
go test ./...
go build -o skyline ./cmd/skyline
./skyline inspect testdata/chars/teste
```

## Estrutura

```
cmd/skyline/              CLI
internal/mugen/           parsers de formatos texto (DEF, AIR)
internal/character/       carregador de personagem por pasta
testdata/chars/teste/     fixture mínima de teste (não é personagem de jogo)
```

Módulos previstos na spec e ainda inexistentes: Core, Renderer, Audio, Input, Animation System, Combat System, Stage Loader, Screenpack System, Android Interface.

## Por que não tem APK ainda

O ambiente onde este código foi escrito tem Go e Java, mas não tem Android SDK, Android NDK nem `gomobile`, e o acesso a gerenciadores de pacotes está bloqueado. Então nada de Android foi compilado nem testado aqui.

Para gerar o APK, no seu computador:

1. Instalar JDK 17, Android SDK (com build-tools e platform 33 para Android 13) e Android NDK.
2. Instalar o gomobile: `go install golang.org/x/mobile/cmd/gomobile@latest` e `gomobile init`.
3. Expor o core via `gomobile bind` (gera um `.aar`) e criar o projeto Android (Gradle) que consome esse `.aar` e desenha a tela horizontal em tela cheia.
4. `./gradlew assembleDebug` gera o APK em `app/build/outputs/apk/debug/`.

Os passos 3 e 4 ainda não foram escritos. Antes de chamar qualquer versão de "funcional", o APK precisa ser instalado e testado no Galaxy A03s.

## Próximos passos (ordem sugerida)

1. Decodificador SFF v1/v2 (sprites) e renderer 2D de um quadro.
2. Interpretador de `.cmd` e `.cns` (estados, triggers, controllers) em subconjunto documentado.
3. Loop de luta com dois personagens na arena, hitbox/hurtbox usando as Clsn já lidas.
4. Camada Android (gomobile + tela horizontal + controles touch).
