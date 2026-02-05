package research

type Research struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"        validate:"required"`
	Publication string   `json:"publication" validate:"required"`
	Abstract    string   `json:"abstract"    validate:"required"`
	Short       string   `json:"short"       validate:"required"`
	URL         string   `json:"url"         validate:"required"`
	DOI         string   `json:"doi"         validate:"required"`
	Keywords    []string `json:"keywords"    validate:"required"`
	Authors     []string `json:"authors"     validate:"required"`
}
