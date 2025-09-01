//go:generate go-enum --marshal --nocase --noprefix --lower
package enums

/*
ENUM(

	ASC 			= "ASC"
	DESC			= "DESC"

)
*/
type Sort string
