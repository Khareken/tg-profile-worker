# План: Telegram Profile Worker (Go)

## Context

Нужен worker-сервис, который потребляет ссылки на Telegram-профили (`https://t.me/<username>`)
из очереди, извлекает информацию о профиле и сохраняет её: **изображение профиля → в
RustFS (S3-совместимое объектное хранилище), остальные метаданные → в Elasticsearch**.

MVP-фокус — **сбор картинки профиля**. Остальные поля (имя, био, username, число
подписчиков) собираем «попутно», т.к. они в той же preview-странице, и складываем
их в **карточку персоны** (`PersonData` из [MODELS.md](MODELS.md)).

> **Объём MVP.** Только базовый happy-path: pull-consumer → fetch → store image → index.
> **Без** dead-letter-очередей, **без** ручных backoff-стратегий, **без** retry-обёрток.
> Повторная доставка — штатным механизмом JetStream (`Nak`), не более.

### Подтверждённые факты (разведка)
- **RustFS** — 100% S3-совместим. API-порт `9000`, консоль `9001`, дефолтные креды
  `rustfsadmin/rustfsadmin`. Работаем через `aws-sdk-go-v2` с кастомным endpoint +
  `UsePathStyle=true`.
- **t.me/<username>** — публичная preview-страница содержит OpenGraph-мета:
  `og:title` (имя), `og:image` (URL фото с CDN `cdn*.telesco.pe`), `og:description`
  (био), для каналов — число подписчиков в тексте. Авторизация не требуется.
- Окружение: Go 1.22.2, Docker присутствуют.

### Расположение проекта
Корень проекта: **`/home/kareken/GolandProjects/tg-profile-worker`** (все пути ниже —
относительно этого каталога). Module path: `github.com/kareken/tg-profile-worker`.

### Принятые решения (из уточнений с пользователем)
1. **Источник данных:** HTML-скрейпинг og-тегов t.me. Заложить интерфейс `Fetcher`,
   чтобы позже добавить MTProto (gotd/td) без переписывания usecase.
2. **Вход:** брокер очередей — **NATS JetStream** (worker — durable consumer).
3. **Хранилища:** RustFS (S3) для бинарей картинок, Elasticsearch для метаданных.
4. **Модель данных:** результат — **карточка персоны** (`PersonData`, см. MODELS.md),
   а не отдельная сущность `Profile`. Индексируется в общий индекс `infogram-companies`
   с `entityType: 'person'`.
5. **Конфиг:** YAML-файл `./config/config.yml`, парсинг через **viper** в `pkg/config`,
   ENV переопределяет значения файла.
6. **Запуск:** локально через `docker-compose`.

---

## Архитектура (Clean Architecture + Go idioms)

Зависимости направлены **внутрь**: `cmd → adapter → usecase → domain`.
Внутренние слои не знают о внешних. Внешние реализуют интерфейсы (порты), объявленные
во внутренних слоях (Dependency Inversion / SOLID-D).
`pkg/` — переиспользуемые утилиты (config, logger, httpclient), не зависят от `internal`.

```
tg-profile-worker/
├── cmd/
│   ├── worker/
│   │   └── main.go                  # composition root: конфиг → DI → запуск consumer, graceful shutdown
│   └── seed/
│       └── main.go                  # утилита-продьюсер: публикует тестовые URL в NATS
│
├── config/
│   └── config.yml                   # YAML-структура конфигурации (значения по умолчанию)
│
├── pkg/                             # ── переиспользуемые утилиты (без зависимостей от internal) ──
│   ├── config/
│   │   └── config.go                #   Config-структура + загрузка через viper (yaml + ENV override)
│   ├── httpclient/
│   │   └── client.go                #   *http.Client: таймауты, лимит редиректов, User-Agent
│   └── logger/
│       └── logger.go                #   log/slog JSON-хендлер (уровень из конфига)
│
├── internal/
│   ├── domain/                      # ── СЛОЙ 1 — Enterprise Business Rules ──
│   │   ├── person.go                #    PersonCard, PersonIdentity, Avatar (зеркалит PersonData)
│   │   ├── username.go              #    value-object Username (валидация формата t.me)
│   │   ├── errors.go                #    sentinel-ошибки: ErrProfileNotFound, ErrNoImage, ErrInvalidURL
│   │   └── ports.go                 #    ИНТЕРФЕЙСЫ (порты): Fetcher, ImageStore, PersonRepository
│   │
│   ├── usecase/                     # ── СЛОЙ 2 — Application Business Rules ──
│   │   ├── collect_profile.go       #    CollectProfile.Execute: fetch → store image → index person
│   │   ├── collect_profile_test.go  #    юнит-тест на моках портов (table-driven)
│   │   └── mocks_test.go            #    ручные fake-реализации портов для тестов
│   │
│   └── adapter/                     # ── СЛОЙ 3 — Interface Adapters ──
│       ├── fetcher/
│       │   ├── tme_scraper.go        #   driven: реализует domain.Fetcher (HTTP + парс og-тегов)
│       │   ├── tme_scraper_test.go   #   тест на сохранённом HTML-фикстуре
│       │   ├── og_parse.go           #   чистая функция парса OpenGraph из io.Reader
│       │   └── testdata/
│       │       ├── channel.html      #   фикстура: публичный канал (есть og:image)
│       │       └── no_image.html     #   фикстура: профиль без фото
│       ├── storage/
│       │   ├── rustfs_store.go       #   driven: реализует domain.ImageStore (aws-sdk-go-v2 → RustFS)
│       │   └── rustfs_store_test.go  #   интеграц. тест (build-tag integration)
│       ├── search/
│       │   ├── elastic_repo.go       #   driven: реализует domain.PersonRepository (go-elasticsearch)
│       │   ├── mapping.go            #   JSON-маппинг индекса infogram-companies
│       │   └── elastic_repo_test.go  #   интеграц. тест (build-tag integration)
│       └── queue/
│           ├── nats_consumer.go      #   driving: JetStream pull-consumer → usecase.Execute
│           └── stream.go             #   bootstrap стрима/консьюмера (ensure stream)
│
├── deploy/
│   ├── docker-compose.yml           # worker + nats + rustfs + elasticsearch + kibana(опц.)
│   ├── Dockerfile                   # multi-stage build worker (distroless/alpine)
│   └── .env.example                 # ENV-переопределения для config.yml
│
├── go.mod
├── go.sum
├── Makefile                         # build / test / lint / up / down / seed
└── README.md                        # как запустить и проверить
```

> Граница слоёв = граница пакетов. Импорт внутри `internal` разрешён только «снаружи
> внутрь»: `adapter → usecase → domain`. `domain` не импортирует ничего из проекта и ни
> одной внешней библиотеки (только stdlib). `pkg/*` — листовые утилиты, доступны из `cmd`
> и `adapter`, но сами на `internal` не завязаны. Легко проверяется линтером
> `go-arch-lint` / `depguard` в CI.

---

## UML-диаграммы

> Все диаграммы — на **Mermaid**: рендерятся в GoLand (плагин Mermaid), GitHub/GitLab,
> VS Code и Obsidian прямо из Markdown.

### 1. Container diagram (C4, уровень контейнеров)

Что из чего состоит и кто с кем говорит по сети.

```mermaid
flowchart LR
    subgraph ext["Внешний мир"]
        TG["t.me<br/>(публичные preview-страницы)"]
        CDN["cdn*.telesco.pe<br/>(хостинг картинок)"]
    end

    Producer["Producer / seed CLI<br/>(публикует URL)"]

    subgraph runtime["docker-compose runtime"]
        NATS[("NATS JetStream<br/>subject: telegram.profiles.urls")]
        Worker["tg-profile-worker<br/>(Go, этот сервис)"]
        RustFS[("RustFS<br/>S3 :9000")]
        ES[("Elasticsearch<br/>index: infogram-companies :9200")]
    end

    Producer -->|"publish URL"| NATS
    NATS -->|"pull + Ack/Nak"| Worker
    Worker -->|"GET профиль (HTML)"| TG
    Worker -->|"GET og:image (bytes)"| CDN
    Worker -->|"PutObject (avatar)"| RustFS
    Worker -->|"Index PersonData (entityType=person)"| ES
```

### 2. Class diagram (порты и адаптеры, Clean Arch)

Стрелки реализации показывают **Dependency Inversion**: адаптеры зависят от интерфейсов
из `domain`, а не наоборот.

```mermaid
classDiagram
    direction LR

    class PersonCard {
        +PersonIdentity Identity
        +[]Link Links
        +[]ProfileFact Profile
        +[]Source Sources
        +Avatar Avatar
    }
    class PersonIdentity {
        +string FullName
        +[]string Usernames
        +[]string Aliases
        +string Summary
    }
    class Avatar {
        +string SourceURL
        +string ContentType
        +[]byte Data
        +string StorageKey
    }
    PersonCard o-- PersonIdentity
    PersonCard o-- Avatar

    %% ── Порты (domain) ──
    class Fetcher {
        <<interface>>
        +Fetch(ctx, username) PersonCard, error
    }
    class ImageStore {
        <<interface>>
        +Put(ctx, username, avatar) string, error
    }
    class PersonRepository {
        <<interface>>
        +Index(ctx, card) error
    }

    %% ── Usecase ──
    class CollectProfile {
        -Fetcher fetcher
        -ImageStore images
        -PersonRepository repo
        +Execute(ctx, rawURL) error
    }
    CollectProfile ..> Fetcher : uses
    CollectProfile ..> ImageStore : uses
    CollectProfile ..> PersonRepository : uses

    %% ── Адаптеры (реализации портов) ──
    class TmeScraper {
        +Fetch(ctx, username) PersonCard, error
    }
    class RustfsStore {
        +Put(ctx, username, avatar) string, error
    }
    class ElasticRepo {
        +Index(ctx, card) error
    }
    Fetcher <|.. TmeScraper : implements
    ImageStore <|.. RustfsStore : implements
    PersonRepository <|.. ElasticRepo : implements

    %% ── Driving adapter ──
    class NatsConsumer {
        -CollectProfile uc
        +Run(ctx) error
    }
    NatsConsumer ..> CollectProfile : drives
```

### 3. Sequence diagram (обработка одного сообщения)

```mermaid
sequenceDiagram
    autonumber
    participant Q as NATS JetStream
    participant C as NatsConsumer
    participant UC as CollectProfile
    participant F as TmeScraper
    participant TG as t.me / CDN
    participant S as RustfsStore (S3)
    participant ES as ElasticRepo

    Q->>C: msg{ "https://t.me/telegram" }
    C->>UC: Execute(ctx, rawURL)
    UC->>F: Fetch(ctx, "telegram")
    F->>TG: GET /telegram (HTML)
    TG-->>F: og:title, og:image, og:description
    F->>TG: GET og:image
    TG-->>F: image bytes + Content-Type
    F-->>UC: PersonCard{ +Avatar.Data }

    alt есть аватар
        UC->>S: Put(ctx, "telegram", avatar)
        S-->>UC: StorageKey
    else аватара нет
        UC-->>UC: пропустить (ErrNoImage не фатальна)
    end

    UC->>ES: Index(ctx, card)
    Note over ES: infogram-companies, _id = hash("person:"+username)
    ES-->>UC: ok
    UC-->>C: nil

    alt успех
        C->>Q: Ack
    else ошибка
        C->>Q: Nak (повторная доставка JetStream)
    end
```

### 4. State diagram (жизненный цикл сообщения)

```mermaid
stateDiagram-v2
    [*] --> Pending: msg в потоке
    Pending --> InFlight: consumer забрал (pull)
    InFlight --> Done: Execute ok → Ack
    InFlight --> Pending: ошибка → Nak (повторная доставка)
    Done --> [*]
```

### 5. Deployment diagram (docker-compose)

```mermaid
flowchart TB
    subgraph host["Host (docker-compose)"]
        direction TB
        W["worker<br/>build: ./deploy/Dockerfile"]
        N["nats:latest -js<br/>:4222"]
        R["rustfs/rustfs:latest<br/>:9000 api / :9001 консоль<br/>vol: ./data/rustfs"]
        E["elasticsearch:8<br/>:9200<br/>vol: ./data/es"]
        K["kibana:8 (опц.)<br/>:5601"]
    end

    W -->|"nats.url"| N
    W -->|"s3.endpoint"| R
    W -->|"elasticsearch.address"| E
    K -.-> E

    W -. depends_on: healthy .-> N
    W -. depends_on: healthy .-> R
    W -. depends_on: healthy .-> E
```

---

### Слой 1 — `domain`

Доменная модель — **карточка персоны**, зеркалит `PersonData` из [MODELS.md](MODELS.md)
(раздел 2). На MVP заполняем подмножество полей; остальные секции (`education`,
`companies`, `hobbies`, `articles`) — пустые.

```go
// person.go
type PersonCard struct {
    Identity PersonIdentity
    Links    []Link        // og:url, ссылка на t.me-профиль
    Profile  []ProfileFact // свободные факты, напр. «Подписчики» для каналов
    Sources  []Source      // t.me preview-страница как источник
    Avatar   *Avatar       // nil если фото нет
}

type PersonIdentity struct {
    FullName  string   // og:title
    Usernames []string // [username]
    Aliases   []string // []
    Summary   string   // og:description (био)
}

// Avatar — бинарь аватара профиля + ключ хранения в RustFS.
// TODO(MODELS.md): в PersonData/PersonIdentity нет поля под аватар —
// добавить avatar { sourceUrl, storageKey, contentType }. См. TODO в MODELS.md §2.
type Avatar struct {
    SourceURL   string // og:image URL
    ContentType string // image/jpeg ...
    Data        []byte // тело (только в момент пайплайна)
    StorageKey  string // ключ в RustFS, напр. profiles/<username>/avatar.jpg
}
```

```go
// ports.go  — интерфейсы объявлены ЗДЕСЬ, реализованы в adapters (DIP)
type Fetcher interface {
    // Fetch достаёт карточку персоны + сырые байты аватара по username.
    Fetch(ctx context.Context, username string) (*PersonCard, error)
}

type ImageStore interface {
    // Put сохраняет аватар, возвращает StorageKey.
    Put(ctx context.Context, username string, avatar *Avatar) (key string, err error)
}

type PersonRepository interface {
    // Index сохраняет/обновляет карточку персоны.
    // Идемпотентно: _id = первые 16 hex от SHA-256("person:" + queryNormalized).
    Index(ctx context.Context, card *PersonCard) error
}
```

### Слой 2 — `usecase/collect_profile.go`

Единственный сценарий MVP. Конструктор принимает интерфейсы (не конкретику):

```go
type CollectProfile struct {
    fetcher Fetcher
    images  ImageStore
    repo    PersonRepository
    log     *slog.Logger
}

func NewCollectProfile(f Fetcher, s ImageStore, r PersonRepository, l *slog.Logger) *CollectProfile

// Execute:
//   1. fetcher.Fetch(username)         → PersonCard + Avatar.Data
//   2. если есть Avatar: images.Put()  → проставить StorageKey
//   3. repo.Index(card)                → Elasticsearch (infogram-companies)
//   4. вернуть ошибку с обёрткой (fmt.Errorf("...: %w", err)) на каждом шаге
func (uc *CollectProfile) Execute(ctx context.Context, rawURL string) error
```

Правила: usecase **не знает** про HTTP/S3/ES/NATS. Логика «нет аватара — не падаем,
индексируем остальную карточку» живёт здесь.

### Слой 3 — adapters

- **`fetcher/tme_scraper.go`** — реализует `Fetcher`. `http.Get(https://t.me/<username>)`,
  парсинг og-тегов через `golang.org/x/net/html` (или `goquery`) → `PersonCard`:
  `og:title → Identity.FullName`, `username → Identity.Usernames`,
  `og:description → Identity.Summary`, число подписчиков (каналы) → `ProfileFact`.
  Затем второй GET за `og:image` → `Avatar.Data` + Content-Type. Обработка
  приватных/несуществующих → `ErrProfileNotFound`. `username.go` нормализует входной URL
  (`https://t.me/foo`, `t.me/foo`, `@foo`, с `?`/`#`).
- **`storage/rustfs_store.go`** — реализует `ImageStore` через `aws-sdk-go-v2`:
  `config.WithEndpointResolverWithOptions` на `s3.endpoint`, `UsePathStyle=true`,
  статические креды. `PutObject` в bucket `telegram-profiles`, ключ
  `profiles/<username>/avatar.<ext>`. Bucket создаётся при старте (ensure-bucket).
- **`search/elastic_repo.go`** — реализует `PersonRepository` через
  `github.com/elastic/go-elasticsearch/v8`. Индекс `infogram-companies`. Документ —
  как в MODELS.md §6 («Документ истории»): `query`, `queryNormalized`,
  `companyName = Identity.FullName`, `inn = null`, `ogrn = null`, `savedAt`,
  `model = "telegram-scraper"`, `entityType = "person"`, `data = <PersonData JSON>`.
  `_id = SHA-256("person:" + queryNormalized)[:16]` → идемпотентный upsert.
  Маппинг создаётся при старте, если индекса нет.
- **`queue/nats_consumer.go`** — **driving adapter**. JetStream durable pull-consumer на
  subject `telegram.profiles.urls`. На каждое сообщение (тело = raw URL) вызывает
  `CollectProfile.Execute`. При успехе — `Ack`, при ошибке — `Nak` (штатная повторная
  доставка JetStream; **без** ручного backoff и DLQ). Конкурентность через пул воркеров
  (errgroup + семафор), размер из конфига.

### Общие пакеты — `pkg/` + `config/`

- **`config/config.yml`** — YAML со значениями по умолчанию (структура — ниже).
- **`pkg/config/config.go`** — Go-структура `Config` + загрузка через **viper**:
  читает `config/config.yml`, накладывает ENV-переопределения (`AutomaticEnv`),
  валидирует. Подробности — в разделе «Конфигурация».
- **`pkg/httpclient/client.go`** — `*http.Client` с `Timeout`, ограничением редиректов,
  кастомным `User-Agent`.
- **`pkg/logger/logger.go`** — `log/slog` JSON-хендлер; уровень берётся из `config.Log.Level`.

### `cmd/worker/main.go` (composition root)
Здесь и только здесь склеиваются конкретные реализации: `config.Load("config/config.yml")`
→ строим slog-logger, http-client, S3-клиент (RustFS), ES-клиент, NATS-conn → ensure
bucket/index → `NewCollectProfile(scraper, rustfs, elastic, log)` → `nats_consumer.Run(ctx, uc)`.
`signal.NotifyContext` для graceful shutdown.

---

## Поток данных (end-to-end)

```
producer → NATS subject "telegram.profiles.urls"  (тело = https://t.me/<username>)
              │
       nats_consumer (pull, durable, пул воркеров)
              │  Execute(ctx, rawURL)
        ┌─────┴───────── CollectProfile (usecase) ──────────┐
        │ 1. tme_scraper.Fetch → PersonCard{...} + avatar    │
        │ 2. rustfs_store.Put  → StorageKey                  │
        │ 3. elastic_repo.Index(card)                        │
        └─────────────────────────────────────────────────────┘
   аватар    → RustFS bucket telegram-profiles/profiles/<u>/avatar.jpg
   карточка  → ES index infogram-companies (_id=hash("person:<u>"), entityType=person)
```

---

## docker-compose (deploy/docker-compose.yml)

Сервисы:
- **worker** — собирается из `Dockerfile`, зависит от nats/rustfs/elasticsearch.
- **nats** — `nats:latest` с `-js` (JetStream), порт `4222`.
- **rustfs** — `rustfs/rustfs:latest`, порты `9000:9000` `9001:9001`,
  volume `./data/rustfs:/data`, креды через env. ⚠️ контейнер бежит под UID `10001` —
  выставить права на volume.
- **elasticsearch** — `8.x`, single-node, `xpack.security.enabled=false` для локалки,
  порт `9200`, volume для данных.
- **kibana** (опционально) — для просмотра индекса, порт `5601`.

`.env.example` со всеми ENV-переопределениями. Healthchecks +
`depends_on: condition: service_healthy`. Bootstrap JetStream-стрима и ES-индекса —
при старте worker (idempotent), не в compose.

### Конфигурация (`config/config.yml` → `config.Config`)

Базовые значения — в YAML. ENV переопределяет любое поле (viper `AutomaticEnv` +
замена `.` → `_`): напр. `nats.url` ← `NATS_URL`, `s3.endpoint` ← `S3_ENDPOINT`,
`elasticsearch.address` ← `ELASTICSEARCH_ADDRESS`, `worker.concurrency` ← `WORKER_CONCURRENCY`.

```yaml
# config/config.yml — базовая конфигурация воркера.
# ENV переопределяет значения файла (см. .env.example).

log:
  level: info                 # debug | info | warn | error

http:
  timeout: 15s                # таймаут скрейпинга
  user_agent: "tg-profile-worker/1.0"
  max_redirects: 3

worker:
  concurrency: 8              # размер пула воркеров
  image_max_bytes: 10485760   # лимит размера картинки, 10 MiB

nats:
  url: "nats://nats:4222"
  stream: "TG_PROFILES"
  subject: "telegram.profiles.urls"
  durable: "profile-worker"

s3:
  endpoint: "http://rustfs:9000"
  region: "us-east-1"          # фиктивный регион для SDK
  access_key: "rustfsadmin"
  secret_key: "rustfsadmin"
  bucket: "telegram-profiles"

elasticsearch:
  address: "http://elasticsearch:9200"
  index: "infogram-companies"
```

```go
// pkg/config/config.go
package config

import (
    "fmt"
    "strings"
    "time"

    "github.com/spf13/viper"
)

type Config struct {
    Log     LogConfig     `mapstructure:"log"`
    HTTP    HTTPConfig    `mapstructure:"http"`
    Worker  WorkerConfig  `mapstructure:"worker"`
    NATS    NATSConfig    `mapstructure:"nats"`
    S3      S3Config      `mapstructure:"s3"`
    Elastic ElasticConfig `mapstructure:"elasticsearch"`
}

type LogConfig struct {
    Level string `mapstructure:"level"`
}

type HTTPConfig struct {
    Timeout      time.Duration `mapstructure:"timeout"`
    UserAgent    string        `mapstructure:"user_agent"`
    MaxRedirects int           `mapstructure:"max_redirects"`
}

type WorkerConfig struct {
    Concurrency   int   `mapstructure:"concurrency"`
    ImageMaxBytes int64 `mapstructure:"image_max_bytes"`
}

type NATSConfig struct {
    URL     string `mapstructure:"url"`
    Stream  string `mapstructure:"stream"`
    Subject string `mapstructure:"subject"`
    Durable string `mapstructure:"durable"`
}

type S3Config struct {
    Endpoint  string `mapstructure:"endpoint"`
    Region    string `mapstructure:"region"`
    AccessKey string `mapstructure:"access_key"`
    SecretKey string `mapstructure:"secret_key"`
    Bucket    string `mapstructure:"bucket"`
}

type ElasticConfig struct {
    Address string `mapstructure:"address"`
    Index   string `mapstructure:"index"`
}

// Load читает config/config.yml и накладывает ENV-переопределения.
func Load(path string) (*Config, error) {
    v := viper.New()
    v.SetConfigFile(path) // напр. ./config/config.yml
    v.SetConfigType("yaml")
    v.AutomaticEnv()
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // nats.url → NATS_URL

    if err := v.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("read config: %w", err)
    }

    var cfg Config
    if err := v.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("unmarshal config: %w", err)
    }
    return &cfg, nil
}
```

### Маппинг индекса Elasticsearch (`adapter/search/mapping.go`)

Индекс — общий `infogram-companies`, документ-«история» (MODELS.md §6). Тело карточки
лежит в `data` с `enabled: false` (не индексируется, только хранится).

```json
{
  "mappings": {
    "properties": {
      "query":           { "type": "keyword" },
      "queryNormalized": { "type": "keyword" },
      "companyName":     { "type": "text", "fields": { "keyword": { "type": "keyword" } } },
      "inn":             { "type": "keyword" },
      "ogrn":            { "type": "keyword" },
      "savedAt":         { "type": "date" },
      "model":           { "type": "keyword" },
      "entityType":      { "type": "keyword" },
      "data":            { "type": "object", "enabled": false }
    }
  }
}
```

`_id = SHA-256("person:" + queryNormalized)[:16]` → повторная обработка того же профиля
**обновляет** документ (идемпотентность), а не плодит дубликаты.

---

## Зависимости (go.mod)
- `github.com/nats-io/nats.go` — JetStream consumer
- `github.com/aws/aws-sdk-go-v2` (`config`, `credentials`, `service/s3`) — RustFS
- `github.com/elastic/go-elasticsearch/v8` — Elasticsearch
- `golang.org/x/net/html` **или** `github.com/PuerkitoBio/goquery` — парс og-тегов
- `github.com/spf13/viper` — конфиг (yaml + ENV override)
- stdlib: `log/slog`, `net/http`, `context`, `os/signal`, `crypto/sha256`,
  `golang.org/x/sync/errgroup`

---

## Принципы, которые соблюдаем
- **SOLID-S**: каждый adapter — одна ответственность (fetch / store / index / consume).
- **SOLID-O/L**: новый источник (MTProto) = новая реализация `Fetcher`, usecase не трогаем.
- **SOLID-I**: порты узкие (`Fetcher`, `ImageStore`, `PersonRepository`) — по одному методу.
- **SOLID-D**: интерфейсы в `domain`, реализации в `adapters`, склейка в `main`.
- **Go idioms**: интерфейсы определены на стороне потребителя; `context.Context` первым
  аргументом; ошибки оборачиваются `%w`; `accept interfaces, return structs`; никаких
  глобальных синглтонов — всё через конструкторы (ручной DI в main).

---

## Этапы реализации
1. **Скелет**: `go mod init`, структура папок, `config/config.yml` + `pkg/config` (viper),
   `pkg/logger` (slog), `pkg/httpclient`.
2. **Domain**: `person.go`, `errors.go`, `ports.go`.
3. **Fetcher (ядро MVP)**: `username.go` + `tme_scraper.go` (og → PersonCard) + тест на HTML-фикстуре.
4. **Storage**: `rustfs_store.go` (ensure-bucket + PutObject).
5. **Search**: `elastic_repo.go` (ensure-index + upsert в `infogram-companies`, `_id` = person-hash).
6. **Usecase**: `collect_profile.go` + юнит-тест на моках.
7. **Queue**: `nats_consumer.go` + bootstrap стрима, пул воркеров (Ack/Nak, без DLQ/backoff).
8. **main.go**: composition root + graceful shutdown.
9. **Deploy**: `Dockerfile`, `docker-compose.yml`, `.env.example`, `Makefile`, `README`.
10. Опц. **seed-утилита** `cmd/seed/` — публикует тестовые URL в NATS.

---

## Verification (как проверим end-to-end)
1. `make up` (или `docker compose -f deploy/docker-compose.yml up -d`) — поднять
   nats/rustfs/elasticsearch/worker.
2. Дождаться healthy всех сервисов (`docker compose ps`).
3. Опубликовать тестовый URL в NATS: `go run ./cmd/seed https://t.me/telegram`
   (или `nats pub telegram.profiles.urls "https://t.me/telegram"`).
4. **Картинка**: открыть консоль RustFS `http://localhost:9001`
   (`rustfsadmin/rustfsadmin`) → bucket `telegram-profiles` →
   `profiles/telegram/avatar.jpg` присутствует и открывается. Либо
   `aws --endpoint-url http://localhost:9000 s3 ls s3://telegram-profiles/profiles/telegram/`.
5. **Карточка**: найти документ персоны в общем индексе —
   ```
   curl 'http://localhost:9200/infogram-companies/_search?pretty' \
     -H 'Content-Type: application/json' \
     -d '{"query":{"term":{"entityType":"person"}}}'
   ```
   → документ с `companyName`, `entityType: "person"`, `data.identity` (fullName, usernames,
   summary), `data.avatar.storage_key`, `savedAt`.
6. **Юнит-тесты**: `make test` — `tme_scraper_test.go` (парс og → PersonCard из фикстуры) и
   `collect_profile_test.go` (оркестрация на моках) зелёные.
7. Негативные кейсы: несуществующий `https://t.me/__no_such_user__` → лог + `Nak`,
   воркер не падает; профиль без фото → карточка индексируется, аватар пропущен.
