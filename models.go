// Backend me "Model" kya hota hai?

// Model = Data ka structure.

// Jaise ek user ke paas kya information hogi?

// ID
// Name
// Age

// To Go me hum uska blueprint banate hain.

// Ye blueprint hi Model kehlata hai.

// ye tag hum model me hi likhte kyunki model hi decide karta hai ki data bahar kaisa dikhega.

// data ka structure define karna
// JSON representation define karna

package main

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}
