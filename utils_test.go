// package main

// import "testing"

// func TestGetNextID(t *testing.T){
// 	// Arrange
// 	users =[]User{
// 		{ID:1},
// 		{ID:3},
// 		{ID:5},
// 	}
// 	// Act
// 	got:=getNextID()

// 	// Assert
// 	want:=6

// 	if got!=want{
// 		t.Errorf("expected %d, got %d", want, got)
// 	}
// }

// go test -v

// -v ka matlab verbose.
// btaega konsa test run hua

// go test


// package main

// import "testing"

// func TestGetNextID(t *testing.T) {

// 	tests := []struct {
// 		name  string
// 		users []User
// 		want  int
// 	}{
// 		{
// 			name:  "empty users",
// 			users: []User{},
// 			want:  1,
// 		},
// 		{
// 			name: "single user",
// 			users: []User{
// 				{ID: 10},
// 			},
// 			want: 11,
// 		},
// 		{
// 			name: "multiple users",
// 			users: []User{
// 				{ID: 1},
// 				{ID: 3},
// 				{ID: 5},
// 			},
// 			want: 6,
// 		},
// 	}

// 	for _, tt := range tests {

// 		// Arrange
// 		users = tt.users

// 		// Act
// 		got := getNextID()

// 		// Assert
// 		if got != tt.want {
// 			t.Errorf("%s: expected %d, got %d",
// 				tt.name,
// 				tt.want,
// 				got,
// 			)
// 		}
// 	}
// }
package main

import "testing"

func TestGetNextID(t *testing.T) {

	tests := []struct {
		name  string
		users []User
		want  int
	}{
		{
			name:  "empty users",
			users: []User{},
			want:  1,
		},
		{
			name: "single user",
			users: []User{
				{ID: 10},
			},
			want: 11,
		},
		{
			name: "multiple users",
			users: []User{
				{ID: 1},
				{ID: 3},
				{ID: 5},
			},
			want: 6,
		},
	}

	for _, tt := range tests {

		
		t.Run(tt.name, func(t *testing.T) {

		users = tt.users

		got := getNextID()

		if got != tt.want {
			t.Errorf("expected %d, got %d", tt.want, got)
		}

		})

	}
}

// name sirf test case ka naam hota hai.