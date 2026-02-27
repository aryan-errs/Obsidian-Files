![[Pasted image 20260212204520.png]]
- A user would try to access the site via a know URL
- The browser will send a request to DNS (Domain Name Server), usually a 3rd party service, which in response would return the associated IP to that URL
- Then that IP would be used to send HTTP/HTTPs request to the server, which in return would send the HTML, pages or JSON response for rendering
![[Pasted image 20260212205018.png]]
- then as our application grows we separate the database server, this would help us to scale the web server and database server independently
***Now the question comes which database to use?***
- We have relational database that store data in as relations and rows
- We can perform join operations using SQL.
- Then we have non relational databases or NoSQL databases. There are sub-categories in that as well: key-value stores. graph stores, column stores, document stores. 
- NoSQL might be the right choice if:
	- Your app requires super low-latency
	- Your data is unstructured
	- You only need to serialize and deserialize data
	- You need to store massive amount of data
### Vertical Scaling vs Horizontal Scaling
- vertical scaling referred to as "scale up" means the process of adding more power (CPU, RAM, etc) to your servers. Horizontal scaling, referred to as "scale out", allows you to scale by adding more servers into your pool of resources
- traffic is low, vertical scaling is a great option, but since we cannot add unlimited CPU  or any other resource, we have a hard limit on that
- Vertical scaling has a single point of failure
- For large scale applications horizontal scaling is preferred.
- in real world both vertical and horizontal scaling is used
### Load Balancer
- A load balancer evenly distributes the incoming traffic among web servers that are defined in a load-balanced set.![[Pasted image 20260212222922.png]]
- A private IP is an IP address that is only reachable between servers in the same network. It is unreachable over the internet.
### Database Replication
- usually a master/slave relationship between the original(master) and the copies(slaves)
- A master DB generally only supports write operations. A slave DB get copies of the data from the master DB and only supports read operations.
- Master handles, insert, delete, update, basically all data modifying commands
- Most applications require a much higher ratio of read to writes, which is why slaves are in larger number than the masters![[Pasted image 20260212225118.png]]![[Pasted image 20260212225418.png]]
### Cache
- a cache is a temporary storage area that stores the result of the expensive responses or frequently accessed data in memory so that the subsequent requests are served more quickly
- We basically add a new tier called cache tier that is much faster in accessing data than the database, as it stores the most frequently stored data in memory![[Pasted image 20260213211713.png]]
- A temporary data store layer and much faster than database
- A read through cache is basically when  the cache checks if the a request has its response in the cache if it has it send the data to the client and if does not it queries the database, stores the response in cache, and sends it to the client
- Cache eviction: Once the cache memory is full, any requests to add items to the cache might cause existing items to be removed. LRU, LFU, FIFO, etc
### Content Delivery  Network (CDN)
- a network of geographically dispersed servers used to deliver static content.![[Pasted image 20260214003411.png]]![[Pasted image 20260214003439.png]]
- CDN is basically like cache for static files such as images, CSS, javascript, etc
- TTL or time to live is send via headers to the CDN which describes how long the image is cached.![[Pasted image 20260214003753.png]]
### Stateless Web Tier
- each web server in the cluster can access state data from databases. This is called stateless web tier
- A stateful server remembers client data(state) from one request to the next. A stateless server keeps  no state information.![[Pasted image 20260218025441.png]]
- So if a request by user A is send to server 2 then the authentication will fail as server 2 does not have user A's data![[Pasted image 20260218025636.png]]
- in stateless a server in the cluster will fetch state data from the database
- this type of system is simpler, more robust and scalable![[Pasted image 20260218025754.png]]
- in the above image we can see we have moved the session data out of the web tier and stored them in the persistent data store
### Data Centers
- in the below image we can see a setup with 2 data centers. ![[Pasted image 20260218025943.png]]
- In normal operation, users are geoDNS-routed, also known as geo-routed, to the closest data center. with a split traffic of x% in US-east and (100-x)% to US-west.
- In case of any data center outage we can traffic the request to the alive data centers![[Pasted image 20260218030320.png]]
- Challenges that must be resolved to achieve multi-data center setup:
	1. Traffic Redirection: effective tools are needed to direct traffic to the correct data center.  GeoDNS can be used to direct traffic to the nearest data center depending on where a user is located.
	2. Data synchronization: since users from different regions can use different local databases or caches. In failover cases, traffic might be routed to a data center where data is unavailable. A common strategy is to replicate data across multiple data centers.
### A bit about geoDNS
- we can provide more nameservers, closer to the user and redirect the query to the server closest to the user by using smart load balancing mechanism that can locate the origins of the query
- _Imagine this. You have servers in the USA, in Germany, and in India. A visitor from Italy will get the answer to its request from Germany. A Canadian will get it from the American server and a Chinese from the Indian. The traffic will be optimized for speed and load balancing._
### Message Queue
- a durable component, stored in memory, supports asynchronous communication
- input services, called producer/publishers, create messages and publish them to a message queue. Output services or servers, called consumers/subscribers, connect to the queue, and perform actions defined by the messages.  ![[Pasted image 20260224144834.png]]
- so, lets say we need to consume a message, but no consumer is available, so the producer can create the message and publish it to the queue. Whenever any consumer is avalialable, the message will be processed.
### Logging, Metrics and Automation
- Logging: monitoring error logs is important because it helps identify errors and problems in the systems
- Metrics: helps us gain business insights, and understand the health status of the system. 
	- Host level metrics: CPU, Memory, disk I/O, etc. • 
	- Aggregated level metrics: for example, the performance of the entire database tier, cache tier, etc. • 
	- Key business metrics: daily active users, retention, revenue, etc.
- Automation: big and complex system require tools that automate some of the recurring process and improve developers' productivity. CI is one of the example that verifies the pushed code and helps detect problems early. 
### Our system so far
![[Pasted image 20260224150908.png]]
### Database Scaling
![[Pasted image 20260224151432.png]]
#### 1. Vertical Scaling
- also known as scaling up, where we add more power to the system, ie adding more memory, more CPU, etc. 
- drawback is that we can reach a hardware limit in this
- there is also single point of failure
- the overall cost is very high if  our user base grows.
#### 2. Horizontal Scaling
- also known as scaling out, sometimes also referred as sharding
- Sharding separates large database into smaller, more easily managed parts called shards. each shard share the same schema but the actual data on the shard is unique. 
	![[Pasted image 20260224151656.png]]
- Sharding key also known as partition key consists of one or more columns that determine how data is distributed. A SK, allows us to retrieve data efficiently by routing database queries to the correct database.
- Challenges:
	1. Resharding Data: needed when 1) a single shard could no longer hold more data due to rapid growth 2) certain shard might experience shard exhaustion faster than others due to uneven data distribution. When shard exhaustion happens it requires updating the sharding function and moving data around
	2. Celebrity Problem: also called hotspot key problem. Excessive access to a specific shard could cause server overload.
	3. Join and de-normalization: Once a database has been sharded across multiple servers, it is hard to perform join operations across database shards. A common workaround is to de- normalize the database so that queries can be performed in a single table