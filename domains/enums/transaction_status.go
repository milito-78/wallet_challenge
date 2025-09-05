//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	PENDING 		= PENDING
	SUCCESS			= SUCCESS
	FAILED			= FAILED

)
*/
type TransactionStatus string
