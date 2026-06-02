package models

import (
	"database/sql"
	"fmt"
	"itips-go-demo/database"

	"github.com/lib/pq"
)

type ModuleRelation struct {
	ID       int   `json:"id"`
	Parent   int   `json:"parent"`
	Children []int `json:"children"`
}

func checkParentExist(conn *sql.DB, parentId int) error {
	module := &Module{}

	// Query the DB to check if the parentId exists
	row := conn.QueryRow("SELECT * FROM modules WHERE id = $1", parentId)
	if err := row.Scan(&module.ID, &module.ModuleName, &module.Label, &module.ScreenID); err != nil {
		fmt.Println(err)
		return fmt.Errorf("parent %d does not exist", parentId)
	}
	return nil
}

func checkChildrenExist(conn *sql.DB, children []int) error {
	// Query the DB to check if the children exist
	for _, child := range children {
		module := &Module{}

		row := conn.QueryRow("SELECT * FROM modules WHERE id = $1", child)
		if err := row.Scan(&module.ID, &module.ModuleName, &module.Label, &module.ScreenID); err != nil {
			return fmt.Errorf("children %d does not exist", child)
		}
	}
	return nil
}

func checkChildrenHasParent(conn *sql.DB, children []int) error {
	// Query the DB to check if each child is already associated with a parent
	for _, child := range children {
		row := conn.QueryRow("SELECT * FROM module_relations WHERE $1 = ANY(children)", child)
		var id int
		var parent int
		err := row.Scan(&id, &parent)
		if err != nil {
			return fmt.Errorf("child %d is already associated with a parent %d", child, parent)
		}
	}

	return nil
}

func (m *ModuleRelation) CreateModuleRelation() error {
	conn := database.GetDbConnection()

	// Return error if the parent was not found
	if err := checkParentExist(conn, m.Parent); err != nil {
		return err
	}

	// Return error if any of the children were not found
	if err := checkChildrenExist(conn, m.Children); err != nil {
		return err
	}

	// Return error if any of the children are already associated with a parent
	if err := checkChildrenHasParent(conn, m.Children); err != nil {
		return err
	}

	// Create the module relation
	_, err := conn.Exec("INSERT INTO module_relation (parent, children) VALUES ($1, $2)", m.Parent, pq.Array(m.Children))
	if err != nil {
		return err
	}

	return nil
}
