//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	INCREASE 		= INCREASE
	WITHDRAW 		= WITHDRAW

)
*/
type TransactionReferenceType string
