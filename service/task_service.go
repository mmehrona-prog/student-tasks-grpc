package service

import (
	"context"
	"database/sql"

	// Импортируем сгенерированный код protobuf
	pb "student-tasks/genproto"
)

// Структура сервера, которая хранит подключение к базе данных
type TaskServer struct {
	pb.UnimplementedTaskServiceServer
	DB *sql.DB
}

// 1. Метод создания задачи (Этап 13)
func (s *TaskServer) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.TaskResponse, error) {
	query := `
	INSERT INTO Tasks (Title, Description, Status)
	OUTPUT INSERTED.Id
	VALUES (@p1, @p2, 'new')
	`

	var id int32

	err := s.DB.QueryRow(query, req.Title, req.Description).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &pb.TaskResponse{
		Id:          id,
		Title:       req.Title,
		Description: req.Description,
		Status:      "new",
	}, nil
}

// 2. Метод получения одной задачи по ID (Этап 18)
func (s *TaskServer) GetTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.TaskResponse, error) {
	query := `
	SELECT Id, Title, Description, Status, CreatedAt
	FROM Tasks
	WHERE Id = @p1
	`

	var task pb.TaskResponse

	err := s.DB.QueryRow(query, req.Id).Scan(
		&task.Id,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// 3. Метод получения ВСЕХ задач (Этап 19)
func (s *TaskServer) GetAllTasks(ctx context.Context, req *pb.Empty) (*pb.TaskList, error) {
	query := `
	SELECT Id, Title, Description, Status, CreatedAt
	FROM Tasks
	`

	rows, err := s.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks pb.TaskList

	for rows.Next() {
		var task pb.TaskResponse
		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		tasks.Tasks = append(tasks.Tasks, &task)
	}

	return &tasks, nil
}

// 4. Метод удаления задачи (Этап 20)
func (s *TaskServer) DeleteTask(ctx context.Context, req *pb.GetTaskRequest) (*pb.MessageResponse, error) {
	query := `
	DELETE FROM Tasks
	WHERE Id = @p1
	`

	_, err := s.DB.Exec(query, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "Task deleted",
	}, nil
}

// 5. Метод обновления статуса задачи (Этап 23 — НОВЫЙ)
func (s *TaskServer) UpdateTaskStatus(ctx context.Context, req *pb.UpdateTaskStatusRequest) (*pb.MessageResponse, error) {
	query := `
	UPDATE Tasks
	SET Status = @p1
	WHERE Id = @p2
	`

	_, err := s.DB.Exec(query, req.Status, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "Status updated",
	}, nil
}
