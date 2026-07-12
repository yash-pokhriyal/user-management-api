// Problem

// Abhi tumhara code hai:

// user.ID = len(users) + 1

// Example:

// Users

// ID = 1
// ID = 2
// ID = 3

// Delete:

// DELETE ID = 2

// Bach gaya:

// ID = 1
// ID = 3

// Ab:

// len(users)

// =

// 2

// To naya user banega

// ID = 3 ❌

// Duplicate ID.

// Solution

// Hum maximum ID nikalenge.

// Current IDs

// 1
// 3
// 8
// 10

// ↓

// Maximum

// 10

// ↓

// Next ID

// 11

// Simple.

package main

// Returns next available user ID

func getNextID() int{
	// Start from 0 
	maxId:=0

	// find highest id
	for _,user:=range users{
		if user.ID>maxId{
			maxId = user.ID
		}
	}
	// Return next ID
	return maxId + 1
}