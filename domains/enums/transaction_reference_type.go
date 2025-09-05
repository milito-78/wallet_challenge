//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	INCREASE 		= INCREASE
	DECREASE 		= DECREASE
	WITHDRAW 		= WITHDRAW

)
*/
type TransactionReferenceType string
