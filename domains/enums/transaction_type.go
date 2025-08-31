//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	INCREASE 			= -1
	DECREASE			= 1

)
*/
type TransactionType int
