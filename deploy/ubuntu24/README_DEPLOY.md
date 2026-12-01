# НОТА: бэкенд для Ubuntu 24.04 / Linux amd64

Точная версия указана в BUILD_INFO.json и выводится командой nota --version. Это сборка бэкенда; файлы фронтенда в архив не входят.
Исполняемый файл nota собран с GOOS=linux GOARCH=amd64 CGO_ENABLED=0.
Go и компилятор C на сервере не нужны. Рабочая SQLite, пользователи, проекты, .env и секреты в архив не включены.

## Краткая схема запуска

| Что | Значение |
| --- | --- |
| Команда сервиса | /opt/nota/nota |
| Рабочая папка | /var/lib/nota |
| Пользователь и группа | nota:nota |
| Файл окружения | /etc/nota/nota.env |
| Адрес приложения | http://127.0.0.1:8080 |
| SQLite | /var/lib/nota/nota.db |
| SQLite WAL/SHM | /var/lib/nota/nota.db-wal и nota.db-shm |
| Проверка готовности | GET /healthz |
| WebSocket | /ws/chats (через внешний HTTPS: wss://api.example.com/ws/chats) |
| Журнал | journalctl -u nota |

Не задавайте прокси-префикс /api/: маршруты приложения начинаются с /user, /projects, /ws/chats и т.д.
Nginx должен проксировать исходный путь без переписывания. Пример рассчитан на отдельный домен API.
Подтверждение почты отключено для тестового деплоя. SMTP не требуется.

## 1. Подготовить сервер и распаковать архив

Следующие команды выполняются на Ubuntu от пользователя с sudo. Сервер назначения: x86_64 (uname -m).

```sh
sudo apt update
sudo apt install -y nginx curl openssl sqlite3 ca-certificates
mkdir -p ~/nota-release
# Подставьте путь к загруженному архиву:
tar -xzf ~/nota-linux-amd64.tar.gz -C ~/nota-release
cd ~/nota-release/nota-linux-amd64
sha256sum -c SHA256SUMS
```

Установить пользователя и каталоги (существующего пользователя сначала проверить):

```sh
getent passwd nota
# Если пользователя ещё нет:
sudo useradd --system --user-group --home-dir /var/lib/nota --shell /usr/sbin/nologin nota

sudo install -d -o root -g root -m 0755 /opt/nota
sudo install -d -o root -g nota -m 0750 /etc/nota
sudo install -d -o nota -g nota -m 0750 /var/lib/nota
sudo install -o root -g root -m 0755 nota /opt/nota/nota
/opt/nota/nota --version
```

## 2. Переменные окружения

```sh
sudo install -o root -g nota -m 0640 nota.env.example /etc/nota/nota.env
sudoedit /etc/nota/nota.env
```

Шаблон не содержит секрета. Заполните SECRET_JWT случайной строкой минимум 32 байта.
Например, создайте его на сервере командой openssl rand -hex 32 и перенесите результат в файл.
Не публикуйте результат и не присылайте его в чат. Переменные ниже описаны без значений секретов:

| Переменная | Значение / назначение |
| --- | --- |
| APP_ENV | production |
| HTTP_ADDR | 127.0.0.1:8080 |
| SQLITE_PATH | /var/lib/nota/nota.db, абсолютный путь |
| TRUSTED_PROXY_CIDRS | 127.0.0.1/32: только локальный Nginx |
| CHAT_ALLOWED_ORIGINS | Точные HTTPS-origin фронта через запятую, без путей и завершающего слеша |
| SECRET_JWT | Заполняется на сервере; в комплекте значение отсутствует |
| NOTA_ENV_FILE | Не нужен сервису; для ручного запуска указывает /etc/nota/nota.env |
| TLS_CERT_FILE, TLS_KEY_FILE | Не задавать за Nginx, который завершает HTTPS |

Замените example.com и api.example.com в CHAT_ALLOWED_ORIGINS на свои домены.
Значения origin имеют вид https://example.com, без /page и без пути к WebSocket.
Если фронт и API на одном origin, его также можно указать явно.

Для systemd окружение загружается через EnvironmentFile. Наличие ../.env больше не требуется.
При ручном запуске НЕ выполняйте source файла с неизвестным содержимым: приложение само читает NOTA_ENV_FILE.
Старые .env и относительный ../db.db сохранены только для локальной разработки.

## 3. Создать чистую тестовую SQLite

Инициализация создаёт схему, 30 ролей и 189 технологий. Пользователей, проектов, заявок,
приглашений, уведомлений и сообщений в новой БД нет. Первого пользователя создайте обычной регистрацией.

```sh
sudo -u nota sh -c 'cd /var/lib/nota && exec env NOTA_ENV_FILE=/etc/nota/nota.env /opt/nota/nota --init-db'
```

Режим --init-db не запускает HTTP-сервер. Он откажется работать, если файл БД, -wal или -shm уже существует.
Существующий файл не удаляется и не перезаписывается. Родительский каталог должен существовать и быть доступен nota на запись.
clean.sql в архиве — базовая схема и справочники для просмотра, а не замена --init-db:
команда дополнительно применяет миграции и создаёт таблицы чатов.

Проверка новой базы без вывода каких-либо персональных данных:

```sh
sudo -u nota sqlite3 /var/lib/nota/nota.db 'PRAGMA integrity_check;'
sudo -u nota sqlite3 /var/lib/nota/nota.db 'PRAGMA foreign_key_check;'
sudo -u nota sqlite3 /var/lib/nota/nota.db 'SELECT COUNT(*) FROM users; SELECT COUNT(*) FROM projects; SELECT COUNT(*) FROM chat_messages;'
sudo -u nota sqlite3 /var/lib/nota/nota.db 'SELECT COUNT(*) FROM roles; SELECT COUNT(*) FROM stacks;'
```

Ожидается: integrity_check = ok; foreign_key_check без строк; данные 0/0/0; справочники 30/189.
Для ещё одной чистой базы выберите новый SQLITE_PATH в копии файла окружения и снова выполните --init-db.
Не стирайте используемую базу и её WAL/SHM ради повторной инициализации.
Обычный запуск отказывается работать с отсутствующим файлом или базой без необходимых таблиц.

## 4. Запуск через systemd

```sh
cd ~/nota-release/nota-linux-amd64
sudo install -o root -g root -m 0644 nota.service /etc/systemd/system/nota.service
sudo systemd-analyze verify /etc/systemd/system/nota.service
sudo systemctl daemon-reload
sudo systemctl enable --now nota
sudo systemctl status nota --no-pager
curl --fail http://127.0.0.1:8080/healthz
```

Ожидаемый ответ: {"status":"ok"}.
Точная команда и рабочая папка из unit: WorkingDirectory=/var/lib/nota, ExecStart=/opt/nota/nota, User=nota.

Ручной запуск для диагностики (сначала остановите сервис, чтобы не занять тот же порт дважды):

```sh
sudo systemctl stop nota
sudo -u nota sh -c 'cd /var/lib/nota && exec env NOTA_ENV_FILE=/etc/nota/nota.env /opt/nota/nota'
# Остановить Ctrl+C, затем:
sudo systemctl start nota
```

Полезные команды:

```sh
sudo journalctl -u nota -n 100 --no-pager
sudo journalctl -u nota -f
sudo systemctl restart nota
sudo ss -ltnp 'sport = :8080'
```

В выводе ss приложение должно слушать только 127.0.0.1:8080.
Приложению нужна запись в каталог /var/lib/nota целиком: SQLite создаёт рядом файлы WAL и SHM.
Данные хранятся вне /opt/nota, поэтому обновление бинарника их не заменяет.

## 5. Nginx и HTTPS

Оба файла nginx.*.conf — альтернативные полные конфигурации сайта. Устанавливайте только один из них.
В примере map размещён на уровне http через стандартный sites-enabled Ubuntu.
Фронт размещается отдельно; этот сайт Nginx проксирует только API и WebSocket.

Для первоначальной локальной проверки можно использовать nginx.http.conf:

```sh
cd ~/nota-release/nota-linux-amd64
# Сначала замените api.example.com на домен API в копии конфигурации.
sudo install -o root -g root -m 0644 nginx.http.conf /etc/nginx/sites-available/nota
sudoedit /etc/nginx/sites-available/nota
sudo ln -s /etc/nginx/sites-available/nota /etc/nginx/sites-enabled/nota
sudo nginx -t
sudo systemctl reload nginx
curl --fail -H 'Host: api.example.com' http://127.0.0.1/healthz
```

Если ссылка sites-enabled/nota уже есть, создавать её повторно не нужно.
Не отправляйте настоящие пароли и токены через внешний HTTP. Для пользовательского теста подключите HTTPS.
Домен должен указывать на VDS, сертификат нужно выпустить отдельно для вашего домена.
После выпуска сертификата используйте nginx.https.conf: укажите домен, ssl_certificate и ssl_certificate_key.
Пути в шаблоне предполагают сертификат Let's Encrypt, но сам сертификат в сборку не входит.

```sh
sudo install -o root -g root -m 0644 nginx.https.conf /etc/nginx/sites-available/nota
sudoedit /etc/nginx/sites-available/nota
sudo nginx -t
sudo systemctl reload nginx
curl --fail https://api.example.com/healthz
```

Nginx перезаписывает X-Forwarded-For адресом непосредственного клиента, передаёт Host,
заголовки Upgrade/Connection и использует HTTP/1.1 для WebSocket. Переписывание URI не применяется.
Если перед Nginx стоит ещё CDN/прокси, настройку реального IP нужно согласовать отдельно.
Бэкенд не следует открывать на 0.0.0.0 и не нужно разрешать входящий 8080 в сетевом экране.
Внешние порты для сайта: 80 для перенаправления и 443 для HTTPS; SSH сохраняется по вашей настройке.

## 6. Проверка после выкладки

1. /healthz через loopback и HTTPS возвращает 200.
2. /roles и /stack возвращают справочники.
3. Регистрация возвращает token сразу, без кода из письма; вход работает.
4. У двух тестовых пользователей проверить проект, отклик, приглашение и решение кандидата.
5. В браузере WebSocket /ws/chats переключается на 101; первым кадром передаётся JWT типа auth.
6. Проверить личные сообщения, историю после перезагрузки и ограничения проектного чата.
7. Перезапустить сервис и убедиться, что тестовые данные сохранились в той же SQLite.

Конфигурацию HTTPS/systemd/Nginx необходимо проверить на самом VDS. Сборка выполняется на Windows;
статический ELF проверен отдельно, а функциональные проверки исходников и CLI выполняются нативной сборкой.
Linux, Nginx и systemd в этой рабочей среде не установлены; фактический старт именно на Ubuntu здесь не заявляется.

## 7. Резервная копия и обновление

Не копируйте только nota.db из активно работающего WAL-режима. Для согласованной копии используйте SQLite backup:

```sh
sudo install -d -o nota -g nota -m 0700 /var/lib/nota/backups
sudo -u nota sqlite3 /var/lib/nota/nota.db ".backup '/var/lib/nota/backups/nota-backup.db'"
```

Имя копии выбирайте новым, чтобы сохранить предыдущую. Бэкапы содержат персональные данные.
Для обновления: сохранить резервную копию, остановить nota, заменить только /opt/nota/nota новым бинарником,
оставить /var/lib/nota и /etc/nota на месте, запустить сервис и проверить /healthz и журнал.
Не запускать --init-db при обновлении уже используемой базы. Формальные миграции старых произвольных схем этим релизом не обещаются.

## Источники конфигурации

- https://nginx.org/en/docs/http/websocket.html
- https://nginx.org/en/docs/http/configuring_https_servers.html
- https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html
