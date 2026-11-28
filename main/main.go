package main

import (
	"HOTA/internal/handlers"
	chatHAND "HOTA/internal/handlers/chat"
	projectHAND "HOTA/internal/handlers/project_handlers"
	slotHAND "HOTA/internal/handlers/project_handlers/slot_handlers"
	searchHAND "HOTA/internal/handlers/project_handlers/slot_handlers/search_handlers"
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	chatRepo "HOTA/internal/repositories/chat"
	"HOTA/internal/service"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"

	_ "modernc.org/sqlite"
)

var buildVersion = "dev"
var buildTime = "unknown"

func main() {
	initialize := flag.Bool("init-db", false, "создать чистую тестовую SQLite только по новому пути и завершиться")
	version := flag.Bool("version", false, "показать версию сборки и завершиться")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("неизвестные аргументы запуска")
	}
	if *version {
		fmt.Printf("NOTA %s %s/%s built=%s\n", buildVersion, runtime.GOOS, runtime.GOARCH, buildTime)
		return
	}
	if err := service.LoadEnvironment(); err != nil {
		log.Fatal(err)
	}
	if !*initialize && len(os.Getenv("SECRET_JWT")) < 32 {
		log.Fatal("SECRET_JWT должен содержать минимум 32 байта")
	}
	if _, _, _, err := service.ServerConfig(); err != nil {
		log.Fatal(err)
	}
	filename, err := service.SQLitePath()
	if err != nil {
		log.Fatal(err)
	}
	db, err := openDatabase(filename, *initialize)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *initialize {
		if err := repositories.CreateCleanSchema(db); err != nil {
			log.Fatal(err)
		}
	}
	if err := repositories.ValidateBaseSchema(db); err != nil {
		log.Fatal(err)
	}
	// Дополняем каталог ролей без пересоздания базы.
	if err := repositories.EnsureRoleCatalog(db); err != nil {
		log.Fatal(err)
	}
	// Новые стеки появляются и в существующей базе без её пересоздания.
	if err := repositories.EnsureStackCatalog(db); err != nil {
		log.Fatal(err)
	}
	// Сохраняем пользователей и добавляем недостающий столбец версии сессий.
	if err := repositories.EnsureTokenVersion(db); err != nil {
		log.Fatal(err)
	}
	// Ссылка на репозиторий хранится в отдельном поле проекта.
	if err := repositories.EnsureProjectRepo(db); err != nil {
		log.Fatal(err)
	}
	// Индекс ускоряет атомарную проверку квот проектов.
	if err := repositories.EnsureProjectLimitsSchema(db); err != nil {
		log.Fatal(err)
	}
	// Таблицы чатов создаются без удаления существующих данных.
	if err := chatRepo.EnsureSchema(db); err != nil {
		log.Fatal(err)
	}
	// Изображения удаляются вместе с проектом через внешний ключ.
	if err := repositories.EnsureProjectImages(db); err != nil {
		log.Fatal(err)
	}
	// Комментарии и реакции относятся к проекту и удаляются вместе с ним.
	if err := repositories.EnsureProjectActivity(db); err != nil {
		log.Fatal(err)
	}
	models.UserDB = db
	log.Printf("SQLite: %s", filename)
	if *initialize {
		if _, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
			log.Fatal(err)
		}
		if err := db.Close(); err != nil {
			log.Fatal(err)
		}
		log.Print("Чистая тестовая база создана: только схема, роли и технологии")
		return
	}

	mux := http.NewServeMux()
	// Проверка готовности для Nginx и systemd: без токенов и данных пользователей.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		if err := db.PingContext(ctx); err != nil {
			w.WriteHeader(503)
			fmt.Fprintln(w, "{\"status\":\"unavailable\"}")
			return
		}
		fmt.Fprintln(w, "{\"status\":\"ok\"}")
	})

	auth := func(h http.HandlerFunc) http.Handler { return service.JWTMiddleware(h) }

	// ===== Регистрация / авторизация =====
	mux.HandleFunc("POST /user", handlers.NewUser)
	mux.HandleFunc("POST /user/auth", handlers.Auth)
	mux.HandleFunc("GET /stack", handlers.GetStacks)
	mux.HandleFunc("GET /roles", handlers.GetRoles)

	// ===== Профиль =====
	mux.Handle("GET /profile", auth(handlers.GetUser))
	mux.HandleFunc("GET /profile/other/{id}", handlers.GetUserOtherProfile)

	// ===== Разработчики: список и поиск =====
	mux.Handle("GET /users", auth(handlers.GetUsers))

	// ===== CRUD пользователя =====
	mux.Handle("PUT /user/update", auth(handlers.UpdateUser))
	mux.Handle("PATCH /user/update", auth(handlers.UpdateUser))
	mux.Handle("PUT /user/password", auth(handlers.UpdatePassword))
	mux.Handle("PATCH /user/password", auth(handlers.UpdatePassword))
	mux.Handle("PUT /user/email", auth(handlers.UpdateEmail))
	mux.Handle("PATCH /user/email", auth(handlers.UpdateEmail))
	mux.Handle("DELETE /user/delete", auth(handlers.DeleteUser))

	// ===== Стеки =====
	mux.Handle("POST /user/stack", auth(handlers.AddUserStack))
	mux.Handle("DELETE /user/stack", auth(handlers.DeleteStack))
	mux.Handle("PATCH /user/stack/{id}", auth(handlers.UpdateStackInfo))
	mux.Handle("PUT /user/stack/update", auth(handlers.UpdateStack))
	mux.Handle("PATCH /user/stack/update", auth(handlers.UpdateStack))

	// ===== О себе =====
	mux.Handle("POST /users/about", auth(handlers.DescriptionUser))

	// Гостевой API отдаёт только публичные данные и не использует JWT.
	mux.HandleFunc("GET /public/projects", projectHAND.PublicProjects)
	mux.HandleFunc("GET /public/project/{id}", projectHAND.PublicProject)
	mux.HandleFunc("GET /public/project/{id}/images/{imageID}", projectHAND.PublicProjectImage)

	// ===== вкладка "Проекты" =====
	mux.Handle("GET /projects", auth(projectHAND.SearchProjects))
	// ===== левая панель Проекты =====
	mux.Handle("GET /my/projects", auth(projectHAND.GetMyProjects))

	// ===== Проекты =====
	mux.Handle("POST /project", auth(projectHAND.CreatProject))
	mux.Handle("PATCH /project/{id}/repo", auth(projectHAND.UpdateProjectRepo))
	mux.Handle("PUT /project/{id}/repo", auth(projectHAND.UpdateProjectRepo))
	mux.Handle("GET /project/{id}", auth(projectHAND.GetProject)) // страница проекта
	mux.Handle("PUT /project/{id}/privacy", auth(projectHAND.UpdatePrivateProject))
	mux.Handle("PATCH /project/{id}/privacy", auth(projectHAND.UpdatePrivateProject))
	mux.Handle("PUT /project/{id}/status", auth(projectHAND.UpdateStatusProject))
	mux.Handle("PATCH /project/{id}/status", auth(projectHAND.UpdateStatusProject))
	mux.Handle("PUT /project/{id}", auth(projectHAND.UpdateProject))
	mux.Handle("PATCH /project/{id}", auth(projectHAND.UpdateProject)) // НОВОЕ
	mux.Handle("DELETE /project/{id}", auth(projectHAND.DeleteProject))

	// Владелец управляет фотографиями, просмотр учитывает приватность проекта.
	mux.Handle("POST /project/{id}/images", auth(projectHAND.UploadProjectImage))
	mux.Handle("GET /project/{id}/images/{imageID}", auth(projectHAND.GetProjectImage))
	mux.Handle("DELETE /project/{id}/images/{imageID}", auth(projectHAND.DeleteProjectImage))

	// Обсуждение проекта и одна реакция от каждого пользователя.
	mux.Handle("GET /project/{id}/comments", auth(projectHAND.ListProjectComments))
	mux.Handle("POST /project/{id}/comments", auth(projectHAND.AddProjectComment))
	mux.Handle("DELETE /project/{id}/comments/{commentID}", auth(projectHAND.DeleteProjectComment))
	mux.Handle("PUT /project/{id}/reaction", auth(projectHAND.SetProjectReaction))
	mux.Handle("DELETE /project/{id}/reaction", auth(projectHAND.SetProjectReaction))

	// ===== вкладка "Слоты" =====
	mux.Handle("GET /slots", auth(slotHAND.SearchSlots))

	// поиск кандидатов под слот
	mux.Handle("GET /slot/{id}/candidates", auth(searchHAND.SearchCandidates))

	// ===== Слоты =====
	mux.Handle("POST /project/{id}/slot", auth(slotHAND.CreateSlotInProject))
	mux.Handle("PATCH /slot/{id}", auth(slotHAND.UpdateSlot))
	mux.Handle("DELETE /slot/{id}", auth(slotHAND.DeleteSlot))
	mux.Handle("PUT /slot/{id}/status", auth(slotHAND.UpdateStatusSlot))
	mux.Handle("PATCH /slot/{id}/status", auth(slotHAND.UpdateStatusSlot))

	// ===== Заявки на слоты =====
	mux.Handle("POST /slot/{id}/apply", auth(slotHAND.ApplicationsSlot))
	// Разработчик отзывает свой отклик из очереди.
	mux.Handle("DELETE /slot/{id}/apply", auth(slotHAND.WithdrawApplication))
	mux.Handle("GET /slot/{id}/applications", auth(slotHAND.GetSlotApplications))

	// Приглашаем разработчика на свободный слот.
	mux.Handle("POST /slot/{id}/invite/{userID}", auth(slotHAND.InviteDeveloper))

	// Входящие приглашения и ответы кандидата.
	mux.Handle("GET /inbox", auth(slotHAND.GetInbox))
	mux.Handle("POST /application/{id}/accept", auth(slotHAND.AcceptInvite))
	mux.Handle("POST /application/{id}/decline", auth(slotHAND.DeclineInvite))
	mux.Handle("POST /notifications/read", auth(slotHAND.ReadNotifications))
	mux.Handle("POST /notifications/{id}/read", auth(slotHAND.ReadNotifications))
	mux.Handle("PUT /slot/{id}/approve/{userID}", auth(slotHAND.ApproveApplication))
	mux.Handle("PATCH /slot/{id}/approve/{userID}", auth(slotHAND.ApproveApplication))

	// Знакомство кандидата на слоте
	mux.Handle("POST /slot/{id}/review/{userID}", auth(slotHAND.ReviewApplication))

	mux.Handle("PUT /slot/{id}/reject/{userID}", auth(slotHAND.RejectApplication))
	mux.Handle("PATCH /slot/{id}/reject/{userID}", auth(slotHAND.RejectApplication))
	mux.Handle("DELETE /slot/{id}/member", auth(slotHAND.RemoveSlotMember))

	// HTTP загружает историю; WebSocket доставляет новые сообщения.
	chats := chatHAND.New()
	mux.Handle("GET /chats", auth(chats.DirectList))
	mux.Handle("GET /chats/unread", auth(chats.Unread))
	mux.Handle("GET /chats/projects", auth(chats.ProjectList))
	mux.Handle("GET /chats/{userID}/peer", auth(chats.DirectPeer))
	mux.Handle("GET /chats/{userID}/messages", auth(chats.DirectHistory))
	mux.Handle("POST /chats/{userID}/messages", auth(chats.DirectSend))
	mux.Handle("POST /chats/{userID}/read", auth(chats.DirectRead))
	mux.Handle("GET /project/{id}/messages", auth(chats.ProjectHistory))
	mux.Handle("POST /project/{id}/messages", auth(chats.ProjectSend))
	mux.Handle("POST /project/{id}/messages/read", auth(chats.ProjectRead))
	// Здесь JWT проверяется первым WebSocket-кадром: браузер не умеет задавать Authorization при подключении.
	mux.HandleFunc("GET /ws/chats", chats.Socket)

	addr, cert, key, err := service.ServerConfig()
	if err != nil {
		log.Fatal(err)
	}
	server := service.NewHTTPServer(addr, mux)
	log.Printf("Сервер слушает %s", addr)
	if cert != "" {
		err = server.ListenAndServeTLS(cert, key)
	} else {
		err = server.ListenAndServe()
	}
	if err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

//изучить контекст в БД запросах (завершение запроса при зависании)

// ЗАДАЧИ
// 1. написать 2 функции для уникальности логина и никнейма
// 2. Прописать логику сохранения стека в БД + будем брать из БД и отображать на главной странице

// sql.Open - db, err := sql.Open("sqlite", "app.db") Открывает БД.

// db.Exec Выполняет запрос без результата.
// _, err := db.Exec(`
// CREATE TABLE users(
//     id INTEGER PRIMARY KEY,
//     name TEXT
// )
// `)

// db.Query  Возвращает много строк.
// rows, err := db.Query(
//     "SELECT id, name FROM users",
// )

// db.QueryRow Возвращает одну строку.
// var name string

// err := db.QueryRow(
//     "SELECT name FROM users WHERE id = ?",
//     1,
// ).Scan(&name)

// rows.Next - Переход к следующей записи.
// for rows.Next() {
// }

// rows.Scan - Чтение данных.
// var id int
// var name string

// rows.Scan(&id, &name)

// db.Prepare - Подготовленный запрос.
// stmt, err := db.Prepare(
//     "INSERT INTO users(name) VALUES(?)",
// )

// stmt.Exec("John")
// stmt.Exec("Kate")
// stmt.Exec("Alex")
