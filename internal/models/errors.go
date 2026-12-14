package models

import "errors"

var (
	ErrPlayerNotFound   = errors.New("игрок не найден")
	ErrGameNotFound     = errors.New("игра не найдена")
	ErrInvalidPlayer    = errors.New("игрок не указан")
	ErrInvalidName      = errors.New("некорректная длина имени игрока")
	ErrInvalidDirection = errors.New("некорректное направление удара")
	ErrInvalidShot      = errors.New("укажите targetX от -100 до 100, targetY от 0 до 100 и power от 1 до 100 без direction")
	ErrInvalidID        = errors.New("некорректный ID")
	ErrGameConflict     = errors.New("состояние игры изменилось или серия завершена")
)
