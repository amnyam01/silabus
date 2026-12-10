# Вход через Keycloak

## Подключение к auth.aspc.kz

1. В [админке auth.aspc.kz](https://auth.aspc.kz/admin/) выберите realm `master`, где расположен клиент COS `cos-oidc`. В разделе **Clients** откройте клиент Silabus `silabus-oidc`. Учётные записи ASPC остаются в общем realm.
2. Включите **Client authentication**, **Standard flow** и PKCE `S256`. Для параллельного запуска с COS добавьте `http://127.0.0.1:24681/callback` в **Valid redirect URIs** и `http://127.0.0.1:24680/` в **Valid post logout redirect URIs**. Для развёрнутого Silabus укажите его публичные адреса.
3. Согласуйте с администратором группы доступа к Silabus. Например, создайте `/Silabus/Students`, `/Silabus/Teachers` и `/Silabus/Admins` и назначьте их нужным пользователям. Настройте mappers из раздела ниже в выделенном scope клиента `silabus-oidc`.
4. Возьмите секрет клиента `silabus-oidc` во вкладке **Credentials** и задайте настройки в `backend/.env`.

```dotenv
KEYCLOAK_ISSUER_URL=https://auth.aspc.kz/realms/master
KEYCLOAK_CLIENT_ID=silabus-oidc
KEYCLOAK_CLIENT_SECRET=<секрет клиента silabus-oidc>
KEYCLOAK_STUDENT_GROUP=/Silabus/Students
KEYCLOAK_TEACHER_GROUP=/Silabus/Teachers
KEYCLOAK_ADMIN_GROUP=/Silabus/Admins
AUTH_REGISTRATION_ENABLED=false
```

Для центрального сервера API использует issuer и для запросов токенов. При наличии настройки `KEYCLOAK_BACKCHANNEL_URL` укажите там адрес того же центрального realm или оставьте поле пустым.

В `master` сейчас отключена самостоятельная регистрация. Пользователи входят с существующей учётной записью ASPC. Если администратор разрешит регистрацию для этого сценария, для совместимого маршрута задайте `AUTH_REGISTRATION_ENABLED=true` и `KEYCLOAK_LEGACY_REGISTRATION=true`.

Запустите Silabus из корня проекта. Команда ниже использует свободные порты для работы рядом с COS.

```sh
docker compose --env-file backend/.env --env-file frontend/.env.local \
  --env-file shared/docker/ports.parallel.env -f shared/docker/docker-compose.yml \
  up --build -d --wait --wait-timeout 180
```

После запуска откройте [Silabus на порту 24680](http://127.0.0.1:24680). API доступен на `24681`, PostgreSQL на `24683`. PostgreSQL создаёт схему при первом запуске с пустым томом. Для стандартных портов `3000`, `8080` и `5432` запустите Compose без `ports.parallel.env` и используйте соответствующие адреса возврата в клиенте Keycloak.

## Настройка клиента

API использует confidential OIDC client. Включите **Client authentication** и **Standard flow**, добавьте точный URL `<BASE_URL>/callback` в **Valid redirect URIs** и `<FRONTEND_URL>/` в **Valid post logout redirect URIs**.

Добавьте mapper **Group Membership** с именем claim `groups`, полными путями групп и включением в **token introspection**. Добавьте mapper **Audience** с клиентом Silabus в **Included Client Audience** и включением в access token. Данные профиля берутся из ответа introspection для scope `profile email`. [Документация Keycloak по OIDC](https://www.keycloak.org/securing-apps/oidc-layers)

Задайте переменные окружения в процессе API.

| Переменная | Значение |
| --- | --- |
| `KEYCLOAK_ISSUER_URL` | Полный адрес realm, включая `/realms/<realm>` |
| `KEYCLOAK_BACKCHANNEL_URL` | Необязательный адрес того же realm для запросов токенов и introspection. По умолчанию используется issuer. |
| `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET` | Настройки confidential client |
| `KEYCLOAK_ADMIN_GROUP`, `KEYCLOAK_TEACHER_GROUP`, `KEYCLOAK_STUDENT_GROUP` | Полные пути трёх групп, включая начальный `/`. Учитываются также подгруппы. |
| `BASE_URL`, `FRONTEND_URL` | Публичные origin API и фронтенда без пути. Используйте HTTPS и размещайте их на одном сайте для передачи cookie. HTTP разрешён на loopback. |
| `DATABASE_URL`, `SERVER_PORT` | Подключение PostgreSQL и порт API. В Compose строка подключения использует имя сервиса `db`. |

На существующей базе с таблицей `users` примените [миграцию сессий](migrations/001_create_auth_sessions.sql). Актуальная схема для новой базы находится в [shared/atlas/schema.sql](../shared/atlas/schema.sql).

- `GET /login` открывает Keycloak. `GET /callback` проверяет код, обновляет локальный профиль и возвращает браузер на фронтенд. При совпадении нескольких групп применяется приоритет `admin` → `teacher` → `student`.
- `GET /register` открывает форму регистрации в Keycloak при включённом `AUTH_REGISTRATION_ENABLED`.
- `GET /auth/me` возвращает профиль по сессионной cookie. При вызове с фронтенда передайте `credentials: "include"`.
- `POST /logout` принимает запрос с origin фронтенда или API, отзывает сессию и перенаправляет браузер в Keycloak. Для перехода используйте отправку формы. Keycloak может показать экран подтверждения выхода.

Срок сессии Silabus составляет 24 часа. Роль из Keycloak обновляется при входе. Пользователь с установленным `users.deleted_at` сразу теряет доступ. Учебная группа студента хранится в `users.group_id`.

## Учебные группы

1. На существующей базе примените [миграцию каталога групп](migrations/002_sync_keycloak_groups.sql).
2. Задайте `KEYCLOAK_GROUPS_ROOT_ID` равным `GROUP_ID` из COS. В предоставленном архиве это `ad7f0dae-7b55-458f-afa0-3d58814ce4cc`. В Keycloak включите сервисный аккаунт клиента Silabus и дайте ему права чтения дочерних групп через Admin REST API.
3. Вызовите `POST /groups/sync` с сессионной cookie администратора Silabus и заголовком `Origin` с адресом API или фронтенда. Повторяйте запрос после изменений каталога. Ответ содержит число импортированных групп в поле `count`.

Как и COS, Silabus читает непосредственные дочерние группы, сохраняет их Keycloak UUID и берёт квалификацию из атрибута `mail`, а специальность из `description`. Исчезнувшие группы скрываются из каталога. Их записи сохраняются для связанных уроков.

Студент получает группу при следующем входе, если ровно один путь из claim `groups` совпадает с активной импортированной группой. Claim должен содержать полные пути учебных групп, а также группы доступа приложения. При отсутствии совпадения или нескольких совпадениях назначение очищается. Если `KEYCLOAK_GROUPS_ROOT_ID` пуст, Silabus использует существующие локальные назначения.

`GET /groups` возвращает активные группы по сессионной cookie. Преподаватели и администраторы видят весь каталог, студент видит свою группу.

## Запросы к PostgreSQL

Запросы находятся в [queries.sql](pkg/sql/queries.sql). После изменений выполните `sqlc generate` из каталога `backend` с помощью sqlc 1.30.0.
