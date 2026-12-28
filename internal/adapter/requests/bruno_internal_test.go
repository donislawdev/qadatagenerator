package requests

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
)

// TestEveryFileOfABrunoFolderCanBeReplaced holds the names a later run may
// replace to the names a run gives, also past the width a number is padded to.
func TestEveryFileOfABrunoFolderCanBeReplaced(t *testing.T) {
	for _, number := range []int{1, 99_999, 100_000, 12_345_678} {
		name := fileNamed(request.Request{Number: number, Records: []request.Rows{{Entity: "orders", From: number, To: number}}})
		for _, end := range []string{".yml", ".body"} {
			if !brunoNames.MatchString(name + end) {
				t.Errorf("%s would be taken for a file of somebody else", name+end)
			}
		}
	}
	for _, name := range []string{"0001 orders.yml", "orders.yml", "00001 orders.txt", "00001orders.yml", "x00001 orders.yml"} {
		if brunoNames.MatchString(name) {
			t.Errorf("%s would be replaced, and no run writes it", name)
		}
	}
}
