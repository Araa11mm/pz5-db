Практическое занятие №5



Тема: подключение к PostgreSQL через database/sql.

Выполнение запросов INSERT и SELECT.



Выполнил: Нерсисян Арам Овикович.

Группа: ЭФМО-01-26.

Вуз: РТУ МИРЭА.

Дата выполнения: 01.12.2026.



Описание



Консольная программа на Go работает с PostgreSQL через

database/sql и драйвер github.com/jackc/pgx/v5/stdlib.

Данные сохраняются в базе после завершения программы.



Проверенное окружение



Windows, Go 1.27.2, PostgreSQL 15.19.

Для команд ниже используется PowerShell.



Структура



db.go — подключение, проверка доступности и настройки пула.

repository.go — модель Task и SQL-запросы.

main.go — демонстрация записи, чтения и фильтрации.

pool\_test.go — измерение работы пула соединений.

go.mod и go.sum — зависимости проекта.



Подготовка базы данных



Подключитесь через psql под пользователем postgres.

Если базы todo ещё нет, создайте её:



CREATE DATABASE todo;



Подключитесь к базе:



\\c todo



Создайте таблицу:



CREATE TABLE IF NOT EXISTS tasks (

&#x20;   id         SERIAL PRIMARY KEY,

&#x20;   title      TEXT        NOT NULL,

&#x20;   done       BOOLEAN     NOT NULL DEFAULT FALSE,

&#x20;   created\_at TIMESTAMPTZ NOT NULL DEFAULT NOW()

);



Для демонстрации выполненной задачи можно добавить запись:



INSERT INTO tasks (title, done) VALUES ('First task from psql', TRUE);



Настройка подключения



Откройте PowerShell в корневой папке проекта.

Запросите пароль PostgreSQL:



$pgCredential = Get-Credential -UserName postgres -Message "Введите пароль PostgreSQL"



Затем выполните одной строкой:



$env:DATABASE\_URL = "postgres://postgres:$(\[Uri]::EscapeDataString($pgCredential.GetNetworkCredential().Password))@localhost:5432/todo?sslmode=disable"



После этого:



Remove-Variable pgCredential



DATABASE\_URL действует в текущем окне PowerShell.

Пароль вводится при запуске и не хранится в исходном коде.



Запуск



В том же PowerShell выполните:



go mod download

go run .



Каждый запуск создаёт одну задачу через CreateTask и две через

CreateMany. Затем программа показывает найденную по ID задачу,

выполненные, невыполненные и все записи.



Функции репозитория



CreateTask — INSERT с параметром $1 и возвратом ID.

ListTasks — SELECT всех задач по порядку ID.

ListDone — SELECT с условием WHERE done = $1.

FindByID — SELECT одной задачи по ID.

CreateMany — массовая вставка в транзакции.

При ошибке до успешного Commit выполняется откат транзакции.



Проверка данных через psql



SELECT \* FROM tasks ORDER BY id;



Форматирование, проверка и сборка



go fmt ./...

go vet ./...

go build -o pz5-db.exe .



Измерение пула



При заданной DATABASE\_URL выполните:



go test -run TestConnectionPool -v -count=1



Тест сравнивает 20 параллельных запросов SELECT pg\_sleep(0.05)

при разных ограничениях пула. Таблица задач не изменяется.

Без DATABASE\_URL тест пропускается.



Полученные результаты:

1 открытое / 1 простаивающее соединение: 1,254 с.

5 открытых / 5 простаивающих соединений: 295 мс.

10 открытых / 5 простаивающих соединений: 214 мс.



Для этой тестовой нагрузки выбран лимит 10 открытых соединений.

До 5 простаивающих соединений сохраняются для повторного использования.

Максимальный срок жизни соединения — 30 минут.



Результаты измерения относятся к локальному тесту с задержкой:

для другой нагрузки настройки нужно оценивать отдельно.



Обработка ресурсов и ошибок



PingContext проверяет подключение с таймаутом 2 секунды.

В main.go операции ограничены контекстом с таймаутом.

Результаты SELECT закрываются через rows.Close().

Проверяются ошибки запросов, Scan и rows.Err().

Параметры передаются отдельно от SQL через плейсхолдеры.

