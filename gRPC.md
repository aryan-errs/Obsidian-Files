- a client application can call a method on a server application on a different machine as if it were a local object making it easier to create distributed applications and services
- alike many RPC systems, gRPC is also based around the idea of defining a service, specifying the methods that can be called remotely with their parameters and return types
- the server implements this interface and runs a gRPC server to handle client calls
- a stub is a local object that acts like the server![[Pasted image 20260225154405.png]]
- When you call a method on a gRPC stub:
	- You’re not running that function locally
	- The stub sends the request to the server
	- The server runs the real function
	- The result comes back
### Working with Protocol Buffers
- Protocol Buffers are a language and platform neutral extensible mechanism for serializing structured data
- like JSON, but smaller and faster
- provide a serialization format for packets of typed, structured data that are up to a few megabytes in size. 
```json
edition = "2023";

message Person {
  string name = 1;
  int32 id = 2;
  string email = 3;
}
```
- Compiling this `.proto` file creates a `Builder` class that you can use to create new instances, as in the following Java code:
```java
Person john = Person.newBuilder()
    .setId(1234)
    .setName("John Doe")
    .setEmail("jdoe@example.com")
    .build();
output = new FileOutputStream(args[0]);
john.writeTo(output);
```
- You can then deserialize data using the methods protocol buffers creates in other languages, like C++:
```cpp
Person john;
fstream input(argv[1], ios::in | ios::binary);
john.ParseFromIstream(&input);
int id = john.id();
std::string name = john.name();
std::string email = john.email();
```
### Core Concepts
- gRPC is based around the idea of defining services. specifying the methods that can be called remotely along with their parameters and return types
- Protocol Buffer is used as Interface Definition Language
```proto
service HelloService {
  rpc SayHello (HelloRequest) returns (HelloResponse);
}

message HelloRequest {
  string greeting = 1;
}

message HelloResponse {
  string reply = 1;
}
```
- gRPC lets you define 4 kinds of service methods
	1. Unary RPCs where client sends a single request to the server and gets a single response back
	   *`rpc SayHello(HelloRequest) returns (HelloResponse);`*
	2. Server streaming RPCs, he client sends a request to the server and gets a stream to read a sequence of messages back. The client reads from the returned stream until there are no more messages. gRPC guarantees message ordering within an individual RPC call.
	   *`rpc LotsOfReplies(HelloRequest) returns (stream HelloResponse);`*
	3. Client streaming RPCs, where the client writes a sequence of messages and sends them to the server, again using a provided stream. Once the client has finished writing the messages, it waits for the server to read them and return its response. Again gRPC guarantees message ordering within an individual RPC call.
	   *`rpc LotsOfGreetings(stream HelloRequest) returns (HelloResponse);`*
	4. Bidirectional streaming RPCs, where both sides send a sequence of messages using a read write stream The two streams operate independently, so clients and servers can read and write in whatever order they like: for example, the server could wait to receive all the client messages before writing its responses, or it could alternately read a message then write a message, or some other combination of reads and writes. The order of messages in each stream is preserved.
	   *`rpc BidiHello(stream HelloRequest) returns (stream HelloResponse);`*
### Using the API