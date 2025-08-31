//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	DEPOSIT 		= DEPOSIT
	WITHDRAW 		= WITHDRAW
	REFUND 			= REFUND
	INCREASE 		= INCREASE

)
*/
type TransactionReferenceType string
