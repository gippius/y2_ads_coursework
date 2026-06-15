package domain

type Client struct {
	LicenseNumber string
	FullName      string
	Passport      string
	Address       string
}

type Car struct {
	RegNumber string
	Brand     string
	Color     string
	Year      int
	Available bool
}

type Rental struct {
	LicenseNumber string
	RegNumber     string
	IssueDate     string
	ReturnDate    string
}
