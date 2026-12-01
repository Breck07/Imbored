package algorithm

/*
This struct defines the vulnerability
*/
type Vulnerability struct {
	ID          string
	CWE         string
	StartLine   int
	EndLine     int
	Description string
	Severity    float64 // Severity score 0.0 - 10.0
}
