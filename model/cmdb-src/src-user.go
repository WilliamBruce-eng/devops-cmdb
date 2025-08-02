package cmdb_src

type Srcuser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name" gorm:"column:nickname"`
	Email    string `json:"email"`
}
