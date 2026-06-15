# Модели данных Infogram

Справочник всех структурных типов проекта: поля, типы и место хранения.

**Источники типов:** `src/lib/*.ts`, `src/store/*.ts`, `src/widgets/core/types.ts`.

**Хранилища:**
| Хранилище | Индекс / ключ | Назначение |
|-----------|---------------|------------|
| Elasticsearch | `infogram-companies` (env: `VITE_ES_INDEX`) | Карточки компаний и персон, enrichments, relations-ссылки |
| Elasticsearch | `infogram-relations` (env: `VITE_ES_RELATIONS_INDEX`) | Отчёты режима RELATIONS |
| Elasticsearch | `infogram-terminal-widgets` (env: `VITE_ES_TERMINAL_INDEX`) | Динамические виджеты терминала |
| Elasticsearch | `infogram-company-targets` (env: `VITE_ES_TARGETS_INDEX`) | Рабочие «таргеты» (списки карточек) |
| localStorage | `infogram-history-ui-v1` | UI-состояние панели истории (`collapsed`) |
| localStorage | `infogram-chat-v2` | UI чата (`collapsed`, `pinnedId`) |
| localStorage | `infogram-company-targets-v1` | Legacy-импорт таргетов (одноразовая миграция) |
| Память (Zustand) | — | Текущая карточка, чат, layout, виджеты терминала |

`_id` документов в `infogram-companies`: SHA-256 от `queryNormalized` (первые 16 hex), для person — от `person:{queryNormalized}`.

---

## 1. Карточка компании (`CompanyData`)

**Файл:** `src/lib/companyTypes.ts`  
**Источник:** xAI (JSON Schema `company_data` в `src/lib/companyPrompt.ts`)  
**Хранение:** ES `infogram-companies` → поле `data`

| Поле | Тип | Описание |
|------|-----|----------|
| `identity` | `CompanyIdentity` | Реквизиты и общие сведения |
| `activities` | `CompanyActivities` | ОКВЭД и теги деятельности |
| `financials` | `CompanyFinancialYear[]` | Финансы по годам |
| `contracts` | `CompanyContracts` | Госконтракты 44/223-ФЗ |
| `related` | `CompanyRelated` | Дочки и аффилиаты |
| `news` | `CompanyNewsItem[]` | Новости |
| `risks` | `CompanyRisks` | Риски (санкции, банкротство, суды) |
| `sources` | `CompanySource[]` | Источники, использованные при сборе |
| `profile` | `CompanyProfileFact[]` | Свободные факты key-value |
| `links` | `CompanyLink[]` | Внешние ссылки (сайты, соцсети, реестры) |
| `map?` | `CardMapData \| null` | Геокодированные адреса (клиент, не xAI) |

### `CompanyIdentity`

| Поле | Тип | Описание |
|------|-----|----------|
| `fullName` | `string` | Полное наименование |
| `shortName` | `string \| null` | Краткое наименование |
| `inn` | `string \| null` | ИНН |
| `ogrn` | `string \| null` | ОГРН |
| `kpp` | `string \| null` | КПП |
| `okpo` | `string \| null` | ОКПО |
| `registeredAt` | `string \| null` | Дата регистрации |
| `legalForm` | `string \| null` | Организационно-правовая форма |
| `address` | `string \| null` | Юридический адрес |
| `capital` | `string \| null` | Уставный капитал (строка, напр. «738,4 млн руб.») |
| `website` | `string \| null` | Сайт |
| `ceo` | `string \| null` | Руководитель |
| `ceoSince` | `string \| null` | С какого года руководитель |
| `headcount` | `string \| null` | Численность |
| `summary` | `string \| null` | Краткое описание |

### `OkvedCode`

| Поле | Тип | Описание |
|------|-----|----------|
| `code` | `string` | Код ОКВЭД |
| `title` | `string` | Наименование вида деятельности |

### `CompanyActivities`

| Поле | Тип | Описание |
|------|-----|----------|
| `primary` | `OkvedCode \| null` | Основной ОКВЭД |
| `additional` | `OkvedCode[]` | Дополнительные ОКВЭД |
| `tags` | `string[]` | Теги деятельности |

### `CompanyFinancialYear`

| Поле | Тип | Описание |
|------|-----|----------|
| `year` | `string` | Год |
| `revenue` | `string \| null` | Выручка |
| `netProfit` | `string \| null` | Чистая прибыль |
| `capital` | `string \| null` | Капитал |
| `taxes` | `string \| null` | Налоги |

### `CompanyContracts`

| Поле | Тип | Описание |
|------|-----|----------|
| `totalCount` | `number \| null` | Общее число контрактов |
| `totalAmount` | `string \| null` | Общая сумма |
| `asSupplier` | `ContractRoleSummary \| null` | Роль поставщика |
| `asCustomer` | `ContractRoleSummary \| null` | Роль заказчика |
| `topCustomers` | `ContractCounterparty[]` | Топ заказчиков |
| `topSuppliers` | `ContractCounterparty[]` | Топ поставщиков |

### `ContractRoleSummary`

| Поле | Тип | Описание |
|------|-----|----------|
| `count` | `number \| null` | Количество контрактов |
| `amount` | `string \| null` | Сумма |
| `law` | `string \| null` | Закон (44-ФЗ / 223-ФЗ) |

### `ContractCounterparty`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | Наименование контрагента |
| `inn` | `string \| null` | ИНН |
| `count` | `number \| null` | Число контрактов |
| `amount` | `string \| null` | Сумма |

### `CompanyRelated`

| Поле | Тип | Описание |
|------|-----|----------|
| `subsidiaries` | `RelatedCompany[]` | Дочерние компании |
| `affiliates` | `RelatedCompany[]` | Аффилированные лица |

### `RelatedCompany`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | Наименование |
| `inn` | `string \| null` | ИНН |
| `activity` | `string \| null` | Вид деятельности |

### `CompanyNewsItem`

| Поле | Тип | Описание |
|------|-----|----------|
| `date` | `string \| null` | Дата публикации |
| `title` | `string` | Заголовок |
| `summary` | `string \| null` | Краткое содержание |
| `source` | `string \| null` | Источник |
| `url` | `string \| null` | Ссылка |

### `CompanyRisks`

| Поле | Тип | Описание |
|------|-----|----------|
| `sanctions` | `string \| null` | Санкции |
| `bankruptcy` | `string \| null` | Банкротство |
| `litigation` | `string \| null` | Судебные споры |
| `notes` | `string[]` | Дополнительные заметки |

### `CompanySource`

| Поле | Тип | Описание |
|------|-----|----------|
| `title` | `string` | Название источника |
| `url` | `string` | URL |
| `thumbnailUrl?` | `string \| null` | Превью (og:image, аватар) |

### `CompanyProfileFact`

| Поле | Тип | Описание |
|------|-----|----------|
| `label` | `string` | Подпись факта |
| `value` | `string` | Значение |
| `subject?` | `string \| null` | К чему относится (по умолчанию «company») |
| `source?` | `string \| null` | Атрибуция источника |

### `CompanyLink`

| Поле | Тип | Описание |
|------|-----|----------|
| `label` | `string` | Подпись ссылки |
| `url` | `string` | URL |
| `kind?` | `string \| null` | Категория: official, social, profile, press, registry, database, other |
| `note?` | `string \| null` | Контекст («LinkedIn CEO») |
| `thumbnailUrl?` | `string \| null` | Превью изображения |

---

## 2. Карточка персоны (`PersonData`)

**Файл:** `src/lib/personTypes.ts`  
**Источник:** xAI (JSON Schema в `src/lib/personPrompt.ts`)  
**Хранение:** ES `infogram-companies` → поле `data`, `entityType: 'person'`

| Поле | Тип | Описание |
|------|-----|----------|
| `identity` | `PersonIdentity` | Идентификация и контакты |
| `education` | `PersonEducation[]` | Образование |
| `links` | `CompanyLink[]` | Внешние ссылки (общий тип с компанией) |
| `companies` | `PersonCompanyAffiliation[]` | Связи с компаниями |
| `hobbies` | `PersonHobby[]` | Хобби и интересы |
| `articles` | `CompanyNewsItem[]` | Статьи / упоминания в СМИ |
| `profile` | `CompanyProfileFact[]` | Свободные факты |
| `sources` | `CompanySource[]` | Источники |
| `map?` | `CardMapData \| null` | Геокодированные адреса (клиент) |
| `avatar?` | `PersonAvatar \| null` | **TODO** (нет в текущей xAI-схеме) — аватар профиля. См. блок TODO ниже |

> **TODO (Telegram Profile Worker).** Воркер из [PLAN.md](PLAN.md) собирает аватар
> Telegram-профиля (`og:image` → RustFS), но в `PersonData`/`PersonIdentity` нет поля под
> изображение. Нужно добавить опциональный `avatar`:
>
> ### `PersonAvatar` (TODO)
>
> | Поле | Тип | Описание |
> |------|-----|----------|
> | `sourceUrl` | `string` | Исходный URL (`og:image`, CDN `cdn*.telesco.pe`) |
> | `storageKey` | `string` | Ключ в RustFS (`profiles/<username>/avatar.jpg`) |
> | `contentType` | `string \| null` | MIME, напр. `image/jpeg` |
>
> Альтернатива (если не хотим менять `PersonIdentity`) — переиспользовать
> `CompanySource.thumbnailUrl` / `CompanyLink.thumbnailUrl`, но выделенное поле `avatar`
> чище и явно адресует «фото профиля».
>
> **TODO (мелочи маппинга t.me):**
> - Число подписчиков канала кладём в `profile` как `CompanyProfileFact`
>   (`label: "Подписчики"`) — отдельное поле не требуется.
> - Поле `model` в документе-истории (§6) для скрейпера = `"telegram-scraper"`
>   (не модель xAI). При желании ввести отдельный `source`-дискриминатор.

### `PersonIdentity`

| Поле | Тип | Описание |
|------|-----|----------|
| `fullName` | `string` | ФИО |
| `aliases` | `string[]` | Псевдонимы |
| `birthDate` | `string \| null` | Дата рождения |
| `age` | `string \| null` | Возраст |
| `gender` | `string \| null` | Пол |
| `citizenship` | `string \| null` | Гражданство |
| `inn` | `string \| null` | ИНН |
| `phones` | `string[]` | Телефоны |
| `emails` | `string[]` | Email |
| `usernames` | `string[]` | Никнеймы / логины |
| `summary` | `string \| null` | Краткое описание |

### `PersonEducation`

| Поле | Тип | Описание |
|------|-----|----------|
| `institution` | `string` | Учебное заведение |
| `degree` | `string \| null` | Степень / специальность |
| `years` | `string \| null` | Годы обучения |
| `city` | `string \| null` | Город |
| `url` | `string \| null` | Ссылка |

### `PersonCompanyAffiliation`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | Название компании |
| `role` | `string \| null` | Должность / роль |
| `inn` | `string \| null` | ИНН компании |
| `period` | `string \| null` | Период работы |
| `url` | `string \| null` | Ссылка |

### `PersonHobby`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | Название |
| `details` | `string \| null` | Подробности |
| `source` | `string \| null` | Источник |

---

## 3. Геоданные карточки (`CardMapData`)

**Файл:** `src/lib/mapTypes.ts`  
**Источник:** клиент (геокодирование OSM)  
**Хранение:** вложено в `CompanyData.map` / `PersonData.map` → ES `infogram-companies`

| Поле | Тип | Описание |
|------|-----|----------|
| `provider` | `'osm'` | Провайдер геокодирования |
| `updatedAt` | `string` | ISO-время последнего обновления |
| `pins` | `CardMapPin[]` | Успешно геокодированные точки |
| `unresolved` | `CardMapUnresolved[]` | Адреса, которые не удалось геокодировать |
| `dismissed?` | `string[]` | Raw-адреса, убранные пользователем с карты |

### `CardMapPin`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | Идентификатор пина |
| `raw` | `string` | Исходная строка адреса |
| `field` | `string` | Поле карточки-источника |
| `kind` | `MapLocationKind` | `address` \| `city` \| `place` |
| `lat` | `number` | Широта |
| `lng` | `number` | Долгота |
| `displayName` | `string \| null` | Отображаемое имя от геокодера |

### `CardMapUnresolved`

| Поле | Тип | Описание |
|------|-----|----------|
| `raw` | `string` | Исходный адрес |
| `field` | `string` | Поле-источник |
| `kind` | `MapLocationKind` | Тип локации |
| `reason` | `string` | Причина неудачи |

### `MapAddressCandidate` (вспомогательная, не хранится в ES)

| Поле | Тип | Описание |
|------|-----|----------|
| `raw` | `string` | Строка адреса |
| `sourceId` | `string` | ID карточки-источника |
| `sourceName` | `string` | Имя источника |
| `sourceEntityType` | `'company' \| 'person'` | Тип сущности |
| `field` | `string` | Поле карточки |
| `kind` | `MapLocationKind` | Тип локации |

---

## 4. Отчёт связей (`RelationsReport`)

**Файл:** `src/lib/relationsTypes.ts`  
**Источник:** xAI (режим RELATIONS)  
**Хранение:** ES `infogram-relations` → поле `data`; краткие ссылки — в `infogram-companies` → `relations[]`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | Стабильный ID (= ES `_id`) |
| `createdAt` | `string` | ISO-время создания |
| `model` | `string` | ID модели xAI |
| `userText?` | `string` | Уточнение пользователя |
| `involvedCompanies` | `RelationsInvolvedCompany[]` | Участники анализа |
| `edges` | `RelationsEdge[]` | Рёбра графа связей |
| `sharedCounterparties` | `RelationsSharedCounterparty[]` | Общие контрагенты |
| `sharedPeople` | `RelationsSharedPerson[]` | Общие люди |
| `keyFindings` | `string[]` | Ключевые находки |
| `summary` | `string` | Финальная сводка (1–3 абзаца) |
| `widgets` | `ParsedWidget[]` | Дополнительные плитки |

### `RelationEdgeKind` (union)

`owner`, `subsidiary`, `affiliate`, `beneficiary`, `shared_director`, `shared_address`, `counterparty`, `sanctions_chain`, `group_member`, `education`, `shared_education`, `shared_employer`, `shared_group`, `shared_channel`, `shared_phone`, `shared_email`, `shared_username`, `shared_ip`, `shared_domain`, `family`, `media_mention`, `other` — или произвольная строка.

### `RelationsInvolvedCompany`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string \| null` | ES `_id` карточки или `null` для внешней сущности |
| `name` | `string` | Наименование |
| `inn` | `string \| null` | ИНН |
| `ogrn` | `string \| null` | ОГРН |
| `entityType?` | `'company' \| 'person' \| 'education'` | Тип сущности |

### `RelationsEdge`

| Поле | Тип | Описание |
|------|-----|----------|
| `fromId` | `string` | ID узла-источника |
| `toId` | `string` | ID узла-назначения |
| `kind` | `RelationEdgeKind \| string` | Тип связи |
| `description` | `string` | Описание |
| `evidence` | `string[]` | Факты-основания |

### `RelationsSharedCounterparty`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | Контрагент |
| `inn` | `string \| null` | ИНН |
| `appearsIn` | `string[]` | ID компаний, где встречается |

### `RelationsSharedPerson`

| Поле | Тип | Описание |
|------|-----|----------|
| `name` | `string` | ФИО |
| `role` | `string` | Роль |
| `appearsIn` | `string[]` | ID компаний |

### `RelationsListItem` (список в UI, без полного тела)

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | ID отчёта |
| `createdAt` | `string` | Время создания |
| `model` | `string` | Модель xAI |
| `involvedIds` | `string[]` | ID вовлечённых карточек |
| `involvedNames` | `string[]` | Имена участников |
| `preview` | `string` | Короткая выжимка summary |
| `userText` | `string \| null` | Уточнение пользователя |

### `CompanyRelationLink` (ссылка на отчёт в карточке)

| Поле | Тип | Описание |
|------|-----|----------|
| `relationId` | `string` | ID отчёта |
| `otherIds` | `string[]` | ID остальных участников |
| `otherNames` | `string[]` | Имена остальных участников |
| `summary` | `string` | Короткая выжимка |
| `at` | `string` | ISO-время |

**Хранение:** ES `infogram-companies` → поле `relations[]`

---

## 5. Динамические виджеты (`ParsedWidget`)

**Файл:** `src/lib/parsedWidgetTypes.ts`  
**Источник:** xAI (режим TERMINAL / relations widgets)  
**Хранение:** ES `infogram-terminal-widgets` (терминал) или вложено в `RelationsReport.widgets`

### `ParsedWidget`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | Стабильный ID (= ES `_id`, ключ layout) |
| `promptId` | `string` | ID промпта (`TERMINAL_PARSE_PROMPTS` / `'relations'`) |
| `userText` | `string` | Ввод пользователя (URL / инструкции) |
| `model` | `string` | Модель xAI |
| `createdAt` | `string` | ISO-время создания |
| `data` | `ParsedWidgetData` | Структурированный контент |

### `ParsedWidgetData`

| Поле | Тип | Описание |
|------|-----|----------|
| `title` | `string` | Заголовок плитки |
| `sourceUrl?` | `string` | URL источника |
| `kind` | `ParsedWidgetKind` | `list` \| `table` \| `cards` \| `kv` \| `text` |
| `columns?` | `string[]` | Заголовки столбцов (`table`) |
| `rows?` | `string[][]` | Строки таблицы (`table`) |
| `items?` | `ParsedWidgetItem[]` | Элементы (`list` / `cards`) |
| `kv?` | `ParsedKeyValue[]` | Пары ключ-значение (`kv`) |
| `text?` | `string` | Текстовый блок (`text`) |
| `note?` | `string` | Комментарий модели |

### `ParsedWidgetItem`

| Поле | Тип | Описание |
|------|-----|----------|
| `title?` | `string` | Заголовок |
| `subtitle?` | `string` | Подзаголовок |
| `url?` | `string` | Ссылка |
| `body?` | `string` | Текст |
| `meta?` | `ParsedKeyValue[]` | Метаданные |

### `ParsedKeyValue`

| Поле | Тип | Описание |
|------|-----|----------|
| `label` | `string` | Ключ |
| `value` | `string` | Значение |

---

## 6. Документы Elasticsearch

**Файл:** `src/lib/elastic.ts`

### Документ истории (`infogram-companies`)

| Поле | ES-тип | Описание |
|------|--------|----------|
| `query` | keyword | Исходный запрос пользователя |
| `queryNormalized` | keyword | Нормализованный запрос (для `_id`) |
| `companyName` | text + keyword | Отображаемое имя (company/person) |
| `inn` | keyword | ИНН |
| `ogrn` | keyword | ОГРН (только company) |
| `savedAt` | date | Время сохранения |
| `model` | keyword | Модель xAI |
| `entityType` | keyword | `company` \| `person` |
| `data` | object (не индексируется) | `CompanyData` или `PersonData` |
| `enrichments` | object (не индексируется) | `EnrichmentEntry[]` |
| `relations` | object (не индексируется) | `CompanyRelationLink[]` |

### `HistoryListItem` (список без `data`)

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | ES `_id` |
| `query` | `string` | Запрос |
| `companyName` | `string` | Отображаемое имя |
| `inn` | `string \| null` | ИНН |
| `ogrn` | `string \| null` | ОГРН |
| `savedAt` | `string` | Время сохранения |
| `model` | `string` | Модель |
| `entityType` | `HistoryEntityType` | `company` \| `person` \| `relations` |
| `relationsCount?` | `number` | Число relations-отчётов (вычисляется) |
| `involvedIds?` | `string[]` | Для `entityType === 'relations'` |

### `HistoryFullItem` (полная карточка)

Расширяет `HistoryListItem`:

| Поле | Тип | Описание |
|------|-----|----------|
| `data` | `CompanyData \| PersonData` | Тело карточки |
| `enrichments` | `EnrichmentEntry[]` | Журнал обогащений |
| `relations` | `CompanyRelationLink[]` | Ссылки на relations-отчёты |

### `EnrichmentEntry`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | Стабильный ID |
| `at` | `string` | ISO-время |
| `userText` | `string` | Текст пользователя в чате |
| `reply` | `string` | Ответ Grok |
| `summary` | `string[]` | Bullet-diff по секциям |
| `model` | `string` | Модель xAI |
| `kind?` | `'chat' \| 'delete'` | Происхождение записи |

### Документ relations (`infogram-relations`)

| Поле | ES-тип | Описание |
|------|--------|----------|
| `createdAt` | date | Время создания |
| `model` | keyword | Модель xAI |
| `involvedIds` | keyword[] | ID карточек |
| `involvedNames` | text | Имена участников |
| `userText` | text | Уточнение пользователя |
| `preview` | text | Короткая выжимка |
| `data` | object (не индексируется) | `RelationsReport` |
| `enrichments?` | object (не индексируется) | `EnrichmentEntry[]` |

### `RelationsFullItem`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | ID отчёта |
| `query` | `string` | userText |
| `companyName` | `string` | Имена через « ↔ » |
| `inn` | `null` | Всегда null |
| `ogrn` | `null` | Всегда null |
| `savedAt` | `string` | createdAt |
| `model` | `string` | Модель |
| `entityType` | `'relations'` | Тип |
| `report` | `RelationsReport` | Полное тело |
| `enrichments` | `EnrichmentEntry[]` | Журнал обогащений |

### Документ terminal widget (`infogram-terminal-widgets`)

| Поле | ES-тип | Описание |
|------|--------|----------|
| `id` | keyword | Дублирует `_id` |
| `promptId` | keyword | ID промпта |
| `userText` | text | Ввод пользователя |
| `model` | keyword | Модель xAI |
| `createdAt` | date | Время создания |
| `data` | object (не индексируется) | `ParsedWidgetData` |

### Workspace таргетов (`infogram-company-targets`)

**Документ:** `_id = 'workspace'` (один на кластер)

| Поле | ES-тип | Описание |
|------|--------|----------|
| `updatedAt` | date | Время последнего сохранения |
| `targets` | object (не индексируется) | Массив таргетов |
| `activeTargetId` | keyword | ID активного таргета |
| `legacyImportDone` | boolean | Флаг одноразовой миграции |

### `CompanyTargetsWorkspaceSlice`

| Поле | Тип | Описание |
|------|-----|----------|
| `targets` | `CompanyTarget[]` | Список таргетов |
| `activeTargetId` | `string \| null` | Активный таргет |
| `legacyImportDone` | `boolean` | Миграция из localStorage выполнена |

### `CompanyTarget` (элемент `targets[]`)

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | UUID таргета |
| `name` | `string` | Имя (напр. «Тест») |
| `createdAt` | `string` | ISO-время создания |
| `companyDocIds` | `string[]` | Привязанные `_id` из `infogram-companies` |
| `pinnedDocIds` | `string[]` | Закреплённые карточки (подмножество `companyDocIds`) |

**Хранение в памяти:** `src/store/companyTargetStore.ts` (Zustand), синхронизация с ES.

---

## 7. Diff-структуры merge (подсветка UI)

Используются при chat-enrichment для подсветки изменённых секций. **Не персистятся** — только в памяти (`companyStore.recentChange`).

### `SectionChanges` — компания

**Файл:** `src/lib/companyMerge.ts`

| Секция | Тип | Содержимое |
|--------|-----|------------|
| `identity?` | `IdentityChange` | `fields: Set<keyof CompanyIdentity>` |
| `activities?` | `ActivitiesChange` | primaryAdded, addedAdditional, addedTags |
| `financials?` | `FinancialsChange` | addedYears, updatedYears |
| `contracts?` | `ContractsChange` | флаги totalCount/totalAmount/roles, addedTop* |
| `related?` | `RelatedChange` | addedSubsidiaries, addedAffiliates |
| `news?` | `NewsChange` | addedKeys |
| `risks?` | `RisksChange` | changedFields, addedNotes |
| `sources?` | `SourcesChange` | addedKeys |
| `profile?` | `ProfileChange` | addedKeys |
| `links?` | `LinksChange` | addedKeys |

### `PersonSectionChanges` — персона

**Файл:** `src/lib/personMerge.ts`

| Секция | Тип | Содержимое |
|--------|-----|------------|
| `identity?` | `PersonIdentityChange` | `fields: Set<keyof PersonIdentity>` |
| `education?` | `PersonArrayChange` | addedKeys |
| `links?` | `PersonArrayChange` | addedKeys |
| `companies?` | `PersonArrayChange` | addedKeys |
| `hobbies?` | `PersonArrayChange` | addedKeys |
| `articles?` | `PersonArrayChange` | addedKeys |
| `profile?` | `PersonArrayChange` | addedKeys |
| `sources?` | `PersonArrayChange` | addedKeys |

---

## 8. Состояние UI (Zustand, память)

### `companyStore` — текущая карточка

**Файл:** `src/store/companyStore.ts`  
**Хранение:** только память

| Поле | Тип | Описание |
|------|-----|----------|
| `query` | `string` | Последний запрос |
| `entityType` | `HistoryEntityType` | Тип сущности |
| `status` | `CompanyStatus` | `idle` \| `loading` \| `success` \| `error` |
| `data` | `CardData \| null` | `CompanyData` \| `PersonData` \| `RelationsReport` |
| `error` | `string \| null` | Текст ошибки |
| `requestId` | `number` | Счётчик запросов (abort) |
| `recentChange` | `RecentChange \| null` | Последний diff для подсветки |
| `enrichments` | `EnrichmentEntry[]` | Таймлайн обогащений текущей карточки |

### `RecentChange`

| Поле | Тип | Описание |
|------|-----|----------|
| `changes` | `CardSectionChanges` | SectionChanges \| PersonSectionChanges |
| `at` | `number` | Unix-ms |
| `summary` | `string[]` | Человекочитаемый diff |
| `entryId` | `string \| null` | ID enrichment-записи |

### `chatStore` — чат обогащения

**Файл:** `src/store/chatStore.ts`  
**Хранение:** память + localStorage (`collapsed`, `pinnedId`)

| Поле | Тип | Описание |
|------|-----|----------|
| `collapsed` | `boolean` | Свернут ли чат |
| `pinned` | `PinnedEntity \| null` | Привязанная карточка |
| `hydrating` | `boolean` | Загрузка pinned из ES |
| `messages` | `ChatMessage[]` | Сообщения (не персистятся) |
| `pending` | `boolean` | Ожидание ответа Grok |
| `lastEnrichment` | `LastEnrichment \| null` | Уведомление о чужой карточке |

### `PinnedEntity`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | ES `_id` |
| `query` | `string` | Запрос |
| `model` | `string` | Модель |
| `companyName` | `string` | Отображаемое имя |
| `inn` | `string \| null` | ИНН |
| `entityType` | `HistoryEntityType` | Тип |
| `data` | `ChatCardData` | Снимок карточки |
| `enrichments` | `EnrichmentEntry[]` | Таймлайн |

### `ChatMessage`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | ID сообщения |
| `role` | `ChatRole` | `user` \| `assistant` \| `system` |
| `text` | `string` | Текст |
| `ts` | `number` | Unix-ms |
| `snapshotBefore?` | `ChatCardData` | Снимок до патча (для Undo) |
| `patchSummary?` | `string[]` | Bullet-diff (assistant) |
| `addedLinkMedia?` | `AddedSourceLinkPreview[]` | Новые ссылки с превью |
| `applied?` | `boolean` | Патч на вершине undo-стека |
| `saveError?` | `string` | Ошибка сохранения в ES |
| `durationMs?` | `number` | Длительность запроса Grok |
| `cancelledRequest?` | `boolean` | Заглушка после «Отменить» |

### `historyStore` — панель истории

**Файл:** `src/store/historyStore.ts`  
**Хранение:** память + localStorage (`collapsed`)

| Поле | Тип | Описание |
|------|-----|----------|
| `collapsed` | `boolean` | Свернута ли панель |
| `status` | `HistoryStatus` | Статус загрузки |
| `items` | `HistoryListItem[]` | Список из ES |
| `error` | `string \| null` | Ошибка |

---

## 9. Виджеты терминала (статические)

**Файл:** `src/widgets/core/types.ts`  
**Хранение:** код (не ES); layout — `layoutStore` (localStorage)

### `WidgetDefinition<TData>`

| Поле | Тип | Описание |
|------|-----|----------|
| `id` | `string` | Идентификатор виджета |
| `title` | `string` | Заголовок панели |
| `source?` | `WidgetSourceLink` | Ссылка на источник |
| `defaultLayout?` | Partial LayoutItem | Позиция в grid |
| `query` | `(ctx) => Promise<TData>` | Загрузка данных |
| `View` | `FC<WidgetViewProps<TData>>` | React-компонент |

### `WidgetViewProps<TData>`

| Поле | Тип | Описание |
|------|-----|----------|
| `data` | `TData \| undefined` | Данные |
| `status` | `QueryStatus` | `idle` \| `loading` \| `success` \| `error` |
| `error` | `Error \| null` | Ошибка |

---

## 10. Вспомогательные runtime-типы

### `RelationsSnapshotEntry`

**Файл:** `src/lib/relationsSnapshots.ts`  
**Хранение:** память (Map при просмотре relations)

Discriminated union:
- `{ ok: true, kind: 'company', companyName, data: CompanyData, enrichments }`
- `{ ok: true, kind: 'person', companyName, data: PersonData, enrichments }`
- `{ ok: false, message }`

### `RelationsEdgeHint`

**Файл:** `src/lib/relationsEdgeHints.ts`  
**Хранение:** вычисляется на клиенте, не персистится

| Поле | Тип | Описание |
|------|-----|----------|
| `fromId` | `string` | Узел-источник |
| `toId` | `string` | Узел-назначение |
| `kind` | `string` | Предлагаемый тип ребра |
| `label` | `string` | Подпись |
| `confidence` | `number` | Уверенность 0–1 |

---

## Схема связей

```mermaid
erDiagram
  ES_COMPANIES ||--o{ CompanyData : "data (company)"
  ES_COMPANIES ||--o{ PersonData : "data (person)"
  ES_COMPANIES ||--o{ EnrichmentEntry : enrichments
  ES_COMPANIES ||--o{ CompanyRelationLink : relations
  ES_RELATIONS ||--|| RelationsReport : data
  ES_RELATIONS ||--o{ EnrichmentEntry : enrichments
  ES_TERMINAL ||--|| ParsedWidgetData : data
  ES_TARGETS ||--|| CompanyTargetsWorkspaceSlice : workspace doc
  CompanyData ||--o| CardMapData : map
  PersonData ||--o| CardMapData : map
  RelationsReport ||--o{ ParsedWidget : widgets
  CompanyRelationLink }o--|| RelationsReport : relationId
```
