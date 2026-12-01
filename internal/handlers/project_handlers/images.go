package project

import (
	"HOTA/internal/models"
	repo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Ограничиваем одновременное декодирование, чтобы фотографии не заняли всю память.
var imageWorkers = make(chan struct{}, 2)

func imageIdentity(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", 401)
		return 0, 0, false
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Неверный ID проекта", 400)
		return 0, 0, false
	}
	return user, id, true
}
func imageOwner(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	user, id, ok := imageIdentity(w, r)
	if !ok {
		return 0, 0, false
	}
	p, err := repo.GetProjectByID(id)
	if err != nil {
		http.Error(w, "Проект не найден", 404)
		return 0, 0, false
	}
	if p.OwnerID != user {
		http.Error(w, "Только владелец проекта может менять изображения", 403)
		return 0, 0, false
	}
	if p.Status == "finished" {
		http.Error(w, "Проект завершён", 409)
		return 0, 0, false
	}
	return user, id, true
}

// Принимаем одно JPEG/PNG, проверяем содержимое и сохраняем новый JPEG без метаданных.
func UploadProjectImage(w http.ResponseWriter, r *http.Request) {
	user, id, ok := imageOwner(w, r)
	if !ok {
		return
	}
	if !service.AllowUserAction(w, user, "project-image-upload", 10, time.Minute) {
		return
	}
	select {
	case imageWorkers <- struct{}{}:
		defer func() { <-imageWorkers }()
	default:
		http.Error(w, "Обработка изображений занята. Попробуйте позже", 503)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		http.Error(w, "Нужен multipart/form-data размером до 4 МиБ", 400)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["image"]) != 1 || len(r.MultipartForm.Value) != 0 {
		http.Error(w, "Передайте один файл в поле image", 400)
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Не найден файл image", 400)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (3<<20)+1))
	if err != nil || len(data) > 3<<20 {
		http.Error(w, "Изображение должно быть не больше 3 МиБ", 413)
		return
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 12000000 {
		http.Error(w, "Нужен JPEG или PNG размером до 12 мегапикселей", 400)
		return
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		http.Error(w, "Повреждённое изображение", 400)
		return
	}
	width, height := cfg.Width, cfg.Height
	if width > 1600 || height > 1600 {
		if width >= height {
			height = height * 1600 / width
			width = 1600
		} else {
			width = width * 1600 / height
			height = 1600
		}
	}
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	// Уменьшаем изображение, прозрачные участки рисуем на белом фоне.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := src.At(src.Bounds().Min.X+x*cfg.Width/width, src.Bounds().Min.Y+y*cfg.Height/height).RGBA()
			dst.SetRGBA(x, y, color.RGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((b + 65535 - a) >> 8), 255})
		}
	}
	var encoded bytes.Buffer
	if err = jpeg.Encode(&encoded, dst, &jpeg.Options{Quality: 85}); err != nil {
		http.Error(w, "Ошибка обработки изображения", 500)
		return
	}
	if encoded.Len() > 2<<20 {
		http.Error(w, "Обработанное изображение слишком большое", 413)
		return
	}
	// Один SQL-запрос атомарно проверяет владельца, статус и предел четырёх фото.
	result, err := models.UserDB.Exec(`INSERT INTO project_images(project_id,data,width,height)
 SELECT id,?,?,? FROM projects WHERE id=? AND owner_id=? AND status!='finished'
 AND (SELECT count(*) FROM project_images WHERE project_id=projects.id)<4`, encoded.Bytes(), width, height, id, user)
	if err != nil {
		http.Error(w, "Не удалось сохранить изображение", 500)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Ошибка сохранения", 500)
		return
	}
	if n != 1 {
		http.Error(w, "Допускается до 4 фото; либо проект уже изменился", 409)
		return
	}
	imageID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Ошибка сохранения", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(models.ProjectImage{ID: imageID, URL: fmt.Sprintf("/project/%d/images/%d", id, imageID), Width: width, Height: height})
}

// Файл доступен только тем, кто сейчас может просматривать проект.
func GetProjectImage(w http.ResponseWriter, r *http.Request) {
	user, id, ok := imageIdentity(w, r)
	if !ok {
		return
	}
	allowed, err := repo.CanViewProject(id, user)
	if err != nil {
		http.Error(w, "Ошибка доступа", 500)
		return
	}
	if !allowed {
		http.Error(w, "Изображение не найдено", 404)
		return
	}
	imageID, err := strconv.ParseInt(r.PathValue("imageID"), 10, 64)
	if err != nil || imageID <= 0 {
		http.Error(w, "Неверный ID изображения", 400)
		return
	}
	var data []byte
	err = models.UserDB.QueryRow("SELECT data FROM project_images WHERE id=? AND project_id=?", imageID, id).Scan(&data)
	if err == sql.ErrNoRows {
		http.Error(w, "Изображение не найдено", 404)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка загрузки изображения", 500)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "inline; filename=project.jpg")
	w.Write(data)
}

// Удаление проверяет принадлежность изображения и права в самом запросе.
func DeleteProjectImage(w http.ResponseWriter, r *http.Request) {
	user, id, ok := imageOwner(w, r)
	if !ok {
		return
	}
	imageID, err := strconv.ParseInt(r.PathValue("imageID"), 10, 64)
	if err != nil || imageID <= 0 {
		http.Error(w, "Неверный ID изображения", 400)
		return
	}
	result, err := models.UserDB.Exec(`DELETE FROM project_images WHERE id=? AND project_id=? AND EXISTS(SELECT 1 FROM projects WHERE id=? AND owner_id=? AND status!='finished')`, imageID, id, id, user)
	if err != nil {
		http.Error(w, "Ошибка удаления", 500)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Ошибка удаления", 500)
		return
	}
	if n != 1 {
		http.Error(w, "Изображение не найдено или проект изменился", 404)
		return
	}
	w.WriteHeader(204)
}
