//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	CREATED 		= CREATED
	PENDING 		= PENDING
	SUCCESS 		= SUCCESS
	FAILED 			= FAILED
	CANCELED 		= CANCELED

)
*/
type WithdrawStatus string
