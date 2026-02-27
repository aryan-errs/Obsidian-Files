package main

import (
	proto_buffer "aryan-errs/proto-buffer/github.com/aryan-errs/proto-buffer"
	"log"
	"os"

	"google.golang.org/protobuf/proto"
)

func main() {
	// p := proto_buffer.Person{
	// 	Id:    1234,
	// 	Name:  "John Doe",
	// 	Email: "jdoe@example.com",
	// 	Phones: []*proto_buffer.Person_PhoneNumber{
	// 		{Number: "555-4321", Type: proto_buffer.PhoneType_PHONE_TYPE_HOME},
	// 	},
	// }
	book := &proto_buffer.AddressBook{}
	out, err := proto.Marshal(book)
	if err != nil {
		log.Fatalln("Failed to encode address book:", err)
	}
	if err := os.WriteFile("addressbook", out, 0644); err != nil {
		log.Fatalln("Failed to write address book:", err)
	}
}
