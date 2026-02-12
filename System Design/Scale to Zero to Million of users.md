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