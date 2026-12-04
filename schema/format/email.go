package format

import (
	"net/mail"

	"github.com/benpate/derp"
)

// Email validates an email address and returns the bare "user@host", without any display name
// or comment that came with it.
func Email(arg string) StringFormat {

	const message = "Invalid email Address"

	return func(value string) (string, error) {

		// Allow empty addresses
		if value == "" {
			return "", nil
		}

		// The mail parser's error quotes its input, so it is not passed along
		address, err := mail.ParseAddress(value)

		if err != nil {
			return "", derp.Validation(message)
		}

		// A display name, angle brackets, and a comment are dropped, leaving the bare address
		// ("Barry Gibbs <bg@example.com>" becomes "bg@example.com")
		result := address.Address

		// RULE: The bare address must stand on its own. A quoted local part loses its quotes
		// above, and what is left would be refused the next time this format is applied.
		if again, err := mail.ParseAddress(result); (err != nil) || (again.Address != result) {
			return "", derp.Validation(message, "Email addresses must be a bare user@host")
		}

		return result, nil
	}
}
