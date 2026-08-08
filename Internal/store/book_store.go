package store

import (
	"GoCrud/Internal/model"
	"database/sql"
)

// Contrato del repo
type Store interface {
	GetAll() ([]*model.Libro, error)
	GetByID(id int) (*model.Libro, error)
	Create(book *model.Libro) (*model.Libro, error)
	Update(id int, libro *model.Libro) (*model.Libro, error)
	Delete(id int) error
}

// Implementacion
type store struct {
	db *sql.DB
}

// Instancia de interface store
func New(db *sql.DB) Store {
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Libro, error) {
	q := `SELECT id, title, author FROM books`

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	//Defer cierra la conexion de row al final
	defer rows.Close()

	libros := []*model.Libro{}
	//Iterar sobre los resultados de row
	for rows.Next() {
		b := model.Libro{}
		if err := rows.Scan(&b.ID, &b.Titulo, &b.Autor); err != nil {
			return nil, err
		}
		libros = append(libros, &b)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return libros, nil
}

func (s *store) GetByID(id int) (*model.Libro, error) {
	q := `SELECT id, title, author FROM books WHERE id = ?`

	b := model.Libro{}
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Titulo, &b.Autor)
	//If verifica los errores o posibles errores
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *store) Create(libro *model.Libro) (*model.Libro, error) {
	q := `INSERT INTO books (title, author) VALUES (?, ?)`

	resp, err := s.db.Exec(q, libro.Titulo, libro.Autor)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	libro.ID = int(id)
	return libro, nil
}

func (s *store) Update(id int, libro *model.Libro) (*model.Libro, error) {
	q := `UPDATE books SET title = ?, author = ? WHERE id = ?`
	_, err := s.db.Exec(q, libro.Titulo, libro.Autor, id)
	if err != nil {
		return nil, err
	}

	libro.ID = id

	return libro, nil
}

func (s *store) Delete(id int) error {
	q := `DELETE FROM books WHERE id = ?`
	_, err := s.db.Exec(q)
	if err != nil {
		return err
	}
	return nil

}
