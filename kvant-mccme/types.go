package kvantmccme

// Article is a single article from the Kvant journal archive.
type Article struct {
	Rank   int    `json:"rank"   csv:"rank"   tsv:"rank"`
	Year   int    `json:"year"   csv:"year"   tsv:"year"`
	Issue  int    `json:"issue"  csv:"issue"  tsv:"issue"`
	Author string `json:"author" csv:"author" tsv:"author"`
	Title  string `json:"title"  csv:"title"  tsv:"title"`
	URL    string `json:"url"    csv:"url"    tsv:"url"`
}
