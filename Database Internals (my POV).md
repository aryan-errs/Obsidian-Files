![[Pasted image 20260204033427.png]]
- Client requests arrive through the transport subsystem. Requests come in the form of queries, some sort of query language
- These queries are then forwarded to query processor where they are parsed and validated
- Later access control checks are performed.
- The query is then passed on to query optimizer, which then eliminates impossible or redundant parts of the query and finds the most efficient way to execute it
- The query is usually presented as an execution plan. *A sequence of operations that have to be carried out for its results to be considered complete.*  
- The execution plan is handled by the execution engine, which collects the results of the execution of local and remote operations. Remote execution can involve writing and reading data to and from other nodes in the cluster, and replication.
- **Transaction Manager:** schedules transactions and ensures they cant leave the DB in a logically inconsistent state
- **Lock Manager:** locks on the database objects for the running transactions, ensuring that concurrent operations do not violate physical data integrity
- **Access Methods**: These manage access and organizing data on disk. Access methods include heap files and storage structures such as B-Trees or LSM Trees.
- Buffer manager caches data pages in memory
- Recovery manager manages the operations log and helps restoring the system in case of a fa
### Memory vs Disk based DBMS
- Memory based mostly store data in main memory and use disk for logging and recovery while disk based mostly store data on disk and use memory for caching disk contents or temporary storage
- Accessing memory is much faster then disk which is why most prefer memory based over disk based. But RAM is expensive
- OSs abstract memory management and allow us to think in terms of allocating and freeing the memory chunks. On disk, we have to manage data references, serialization formats, freed memory and fragmentation manually.
- In memory has one downside that it is volatile ie it is not durable. RAM contents are not persistent, software errors, crashes, hardware failures, and power outages can result in data loss. 
### Durability in Memory-Based stores
- In memory DBMS maintains backups on disk to provide durability
- During recovery database contents can be recovered from the backup copy and logs
- Log records are usually applied to backup in batches. After the bath of the log records is processed, backup holds a database snapshot for a specific point in time, and log contents upto this point can be discarded. This is called ***==checkpointing==***. 
- DIsk DBs has limited choice of data structures for quick access where as in memory have faster random access hence allowing them to have a larger pool of data structures. 
- handling variable-size data on disk requires special attention, while in memory it’s often a matter of referencing the value with a pointer.
### Column vs Row oriented DBMS
- Field is an intersection of a column and row: a single value of some type
- Fields belonging to the same column has the same data types
- A collection of values that belong logically to the same record (usually identified by the key) constitutes a row
- Data can be stored row wise or column wise on the disk. Horizontally: storing values belonging to the same row together, Vertically: storing values belonging to the same column together.![[Pasted image 20260204133844.png]]
- Storing entire rows together improves spatial locality.
- Because data on a persistent medium such as a disk is typically accessed block wise (block is the minimal access unit of disk), a single block will contain data for all columns. 
- Column oriented partition data vertically instead of storing it in rows.![[Pasted image 20260204142629.png]]![[Pasted image 20260204142641.png]]
- To reconstruct data tuples, some column stored use implicit IDs (virtual IDs) instead and use the position of the value (basically its offset) to map it back to the related values
### Distinctions and Optimizations
- Reading multiple values for the same column in one run significantly improves cache utilization and computation efficiency.
- if the read data is consumed in records (most or all the columns are requested) and the workload consists mostly of the point queries and range scans, the row-oriented is likely to yield better results. If scans span many rows, or compute aggregate over a subset of columns, it is worth considering a column-oriented approach
### Wide column stores
- data is represented as multi dimensional map, columns are grouped into column families usually storing data of the same type, ans inside each columns family data is stored row-wise
- In simplified way it can be represented as a nested map![[Pasted image 20260204160358.png]]
### Data files and index files
- Main reason to use specialized file organization over flat files are:
  1. Storage efficiency : Files are organized in a way that minimized storage overhead per storage data record
  2. Access efficiency: data can be located in the smallest possible number of steps
  3. Update efficiency: Record updates are performed in a way that minimized the number of changes on the disk
- To locate a record efficiently database systems use indexes: auxiliary data structures that allow it to locate data without scanning an entire table on every access
- Indexes are built using a subset of fields identifying the record
- Data files store data records, while index files store metadata of the records. size of DFs is greater than IFs
- Files are partitioned into pages which typically have the size of a single or multiple blocks
- New records (insertions) and updates to the existing records are represented by key/value pairs. Most modern storage systems do not delete data from pages explicitly. Instead, they use ==***deletion markers (also called tombstones)***==, which contain deletion metadata, such as a key and a timestamp. 
- Space occupied by the records shadowed by their updates or deletion markers is reclaimed during garbage collection, which reads the pages, writes the live (i.e., nonshadowed) records to the new place, and discards the shadowed ones.