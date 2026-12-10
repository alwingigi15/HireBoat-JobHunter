// Package interview builds interview-preparation pages from a built-in question bank (free, offline).
// Questions are picked from the skills found in each company's job description.
// Extend the bank by adding entries to skillBank – keys must match the skill names in resume/skills.go.
package interview

type QA struct {
	Category   string `json:"category"`
	Difficulty string `json:"difficulty"`
	Question   string `json:"question"`
	Answer     string `json:"answer"`
}

func q(cat, diff, question, answer string) QA {
	return QA{Category: cat, Difficulty: diff, Question: question, Answer: answer}
}

const T = "Technical"

var skillBank = map[string][]QA{
	"Go": {
		q(T, "Easy", "What are goroutines and how are they different from OS threads?", "Goroutines are lightweight functions scheduled by the Go runtime, not the OS. They start with a small stack (a few KB) that grows as needed, so you can run hundreds of thousands of them. The runtime multiplexes goroutines onto a small number of OS threads (M:N scheduling), making them much cheaper to create and switch than threads."),
		q(T, "Medium", "How do channels work, and when would you use a buffered channel?", "Channels let goroutines communicate safely by passing values. An unbuffered channel blocks the sender until a receiver is ready (synchronisation). A buffered channel has capacity N, so sends only block when the buffer is full. Use buffered channels for producer/consumer queues or to limit concurrency (a semaphore pattern); use unbuffered when you need a hand-off guarantee."),
		q(T, "Medium", "How do you handle errors in Go, and what is error wrapping?", "Go returns errors as values, and callers check `if err != nil`. Wrapping with `fmt.Errorf(\"context: %w\", err)` adds context while keeping the original error, which can be inspected with `errors.Is` (compare to a sentinel) and `errors.As` (extract a typed error). Panics are reserved for truly unrecoverable situations."),
		q(T, "Hard", "What is context.Context used for?", "context carries cancellation signals, deadlines and request-scoped values across API boundaries and goroutines. For example, an HTTP handler passes r.Context() to DB calls so that if the client disconnects or a timeout hits, all downstream work is cancelled. Always pass it as the first parameter and never store it in structs."),
	},
	"Python": {
		q(T, "Easy", "What is the difference between a list and a tuple?", "Lists are mutable (you can add/remove/change items) and use []. Tuples are immutable and use (). Tuples are hashable (if their items are), so they can be dict keys, and they are slightly faster and signal 'this data should not change'."),
		q(T, "Medium", "Explain decorators with an example.", "A decorator is a function that takes a function and returns a new function that adds behaviour, applied with @decorator. Example: a @timer decorator records the start time, calls the original function, prints the elapsed time and returns the result. Common uses: logging, caching (functools.lru_cache), authentication checks, retries."),
		q(T, "Medium", "What is the GIL and how does it affect concurrency?", "The Global Interpreter Lock in CPython allows only one thread to execute Python bytecode at a time. Threads still help for I/O-bound work (network, disk) because the GIL is released while waiting. For CPU-bound work, use multiprocessing, native extensions (NumPy) or async for I/O concurrency."),
	},
	"Java": {
		q(T, "Easy", "What are the four pillars of OOP in Java?", "Encapsulation (hiding state behind methods), Inheritance (a class extends another to reuse behaviour), Polymorphism (one interface, many implementations: method overriding/overloading), and Abstraction (abstract classes/interfaces expose what, not how)."),
		q(T, "Medium", "Difference between HashMap and ConcurrentHashMap?", "HashMap is not thread-safe and allows one null key. ConcurrentHashMap is thread-safe using fine-grained locking/CAS on buckets, allows concurrent reads and writes without locking the whole map, and does not allow null keys or values."),
		q(T, "Medium", "How does garbage collection work in Java?", "The JVM automatically frees objects that are no longer reachable from GC roots. Heap is split into young generation (new objects, collected frequently) and old generation (long-lived objects). Collectors like G1 balance throughput and pause time; ZGC targets very low pauses."),
	},
	"JavaScript": {
		q(T, "Easy", "What is the difference between let, const and var?", "var is function-scoped and hoisted (initialised as undefined). let and const are block-scoped and in the temporal dead zone until declared. const cannot be reassigned (but objects it points to can still be mutated)."),
		q(T, "Medium", "Explain the event loop.", "JavaScript runs on a single thread. Synchronous code runs on the call stack; async callbacks wait in queues. After the stack is empty, the event loop runs all microtasks (Promise callbacks) first, then takes the next macrotask (setTimeout, I/O). That is why a resolved Promise runs before a setTimeout(0)."),
		q(T, "Medium", "What is a closure?", "A closure is a function that remembers variables from the scope where it was created, even after that scope has finished. Example: a counter factory returns a function that increments a private count variable. Closures are used for data privacy, callbacks and memoisation."),
	},
	"TypeScript": {
		q(T, "Medium", "What is the difference between an interface and a type alias?", "Both describe object shapes. Interfaces can be extended and merged (declaration merging) and are good for public object contracts. Type aliases can also represent unions, intersections, primitives and tuples. In practice: interfaces for object shapes, types for unions and complex compositions."),
		q(T, "Medium", "What are generics and why use them?", "Generics let you write reusable code that works with many types while keeping type safety, e.g. function first<T>(arr: T[]): T. The caller's type flows through, so you avoid `any` and still get autocomplete and compile-time checks."),
	},
	"React": {
		q(T, "Easy", "What is the virtual DOM and why does React use it?", "React keeps a lightweight in-memory tree of the UI. When state changes, it builds a new tree, diffs it with the previous one (reconciliation) and applies only the minimal changes to the real DOM, which is slow to update."),
		q(T, "Medium", "Explain useEffect and its dependency array.", "useEffect runs side effects after render (data fetching, subscriptions). With [] it runs once after mount; with [a, b] it re-runs when a or b change; with no array it runs after every render. Return a cleanup function to unsubscribe or cancel work before the next run/unmount."),
		q(T, "Medium", "How do you optimise performance in a React app?", "Avoid unnecessary re-renders with React.memo, useMemo and useCallback; keep state close to where it's used; virtualise long lists; code-split with React.lazy; use stable keys in lists; and measure with the React Profiler before optimising."),
	},
	"Angular": {
		q(T, "Medium", "What is dependency injection in Angular?", "Angular creates and provides service instances to components through constructors instead of components creating them. Services registered with providedIn: 'root' are singletons. DI improves testability (inject mocks) and loose coupling."),
		q(T, "Medium", "Observables vs Promises?", "A Promise resolves once with one value and is eager. An Observable (RxJS) can emit many values over time, is lazy (runs on subscribe), can be cancelled (unsubscribe) and offers operators like map, switchMap and debounceTime. Angular's HttpClient and forms use Observables."),
	},
	"Node.js": {
		q(T, "Medium", "How does Node.js handle many concurrent requests with one thread?", "Node uses an event-driven, non-blocking I/O model. The main thread runs JavaScript, and I/O (network, file system) is delegated to the OS or libuv's thread pool. When I/O completes, callbacks are queued and handled by the event loop. CPU-heavy work should go to worker threads or separate services."),
		q(T, "Medium", "What is middleware in Express?", "Middleware are functions (req, res, next) that run in order for each request: parsing bodies, logging, auth, error handling. Each can end the response or call next() to pass control on. Error middleware has four parameters (err, req, res, next)."),
	},
	"SQL": {
		q(T, "Easy", "Explain INNER JOIN vs LEFT JOIN.", "INNER JOIN returns only rows with matches in both tables. LEFT JOIN returns all rows from the left table, with NULLs for right-side columns when there is no match. That's useful for finding, e.g., customers with no orders (WHERE right.id IS NULL)."),
		q(T, "Medium", "What are indexes and when can they hurt?", "An index (usually a B-tree) lets the database find rows without scanning the whole table, which speeds up WHERE, JOIN and ORDER BY. They cost extra storage and slow down INSERT/UPDATE/DELETE, and they are useless for low-selectivity columns or when functions are applied to the indexed column."),
		q(T, "Medium", "Find the second-highest salary from an Employee table.", "SELECT MAX(salary) FROM employee WHERE salary < (SELECT MAX(salary) FROM employee); or, using window functions: SELECT salary FROM (SELECT salary, DENSE_RANK() OVER (ORDER BY salary DESC) r FROM employee) t WHERE r = 2;"),
	},
	"PostgreSQL": {
		q(T, "Medium", "What is MVCC in PostgreSQL?", "Multi-Version Concurrency Control keeps multiple versions of a row so readers don't block writers and vice versa. Each transaction sees a consistent snapshot. Old row versions are cleaned up by VACUUM (autovacuum)."),
		q(T, "Medium", "How would you investigate a slow query?", "Run EXPLAIN ANALYZE to see the plan and real timings, look for sequential scans on large tables, bad row estimates and expensive sorts/joins; add or adjust indexes, rewrite the query, update statistics (ANALYZE), and check pg_stat_statements for the worst offenders."),
	},
	"MySQL": {
		q(T, "Medium", "Difference between InnoDB and MyISAM?", "InnoDB supports transactions (ACID), row-level locking, foreign keys and crash recovery, and it's the default. MyISAM has table-level locking, no transactions and no foreign keys; it's mostly legacy today."),
	},
	"MongoDB": {
		q(T, "Medium", "When would you choose MongoDB over a relational database?", "When data is document-shaped with flexible or evolving schema, read patterns fetch whole documents, and horizontal scaling (sharding) matters. Prefer relational databases when you need complex joins, strict consistency across many entities, or heavy multi-row transactions."),
		q(T, "Medium", "What is the aggregation pipeline?", "A sequence of stages ($match, $group, $sort, $project, $lookup…) that transform documents step by step, similar to SQL GROUP BY/JOIN. Put $match early so indexes can be used and less data flows through the pipeline."),
	},
	"Redis": {
		q(T, "Medium", "What are common use cases for Redis?", "Caching (with TTLs), session storage, rate limiting (INCR + EXPIRE), leaderboards (sorted sets), queues/pub-sub and distributed locks. It is in-memory, so it's very fast; persistence via RDB snapshots/AOF is optional."),
		q(T, "Hard", "Explain cache-aside and how you handle cache invalidation.", "Cache-aside: read from cache; on a miss, read from DB and populate the cache with a TTL. On writes, update the DB and delete (not update) the cache key to avoid races. Add TTLs as a safety net, and use jitter to avoid many keys expiring at once (cache stampede)."),
	},
	"Docker": {
		q(T, "Easy", "What's the difference between an image and a container?", "An image is a read-only template (layers of a filesystem plus metadata) built from a Dockerfile. A container is a running instance of an image with its own writable layer, process space and network."),
		q(T, "Medium", "How do you reduce Docker image size?", "Use small base images (alpine/distroless), multi-stage builds (build in one stage, copy only the binary into the final stage), combine RUN steps, clean package caches, and use .dockerignore to keep files out of the build context."),
	},
	"Kubernetes": {
		q(T, "Medium", "Explain Pods, Deployments and Services.", "A Pod is the smallest unit: one or more containers sharing network and storage. A Deployment manages ReplicaSets to keep N pods running and handles rolling updates/rollbacks. A Service gives a stable virtual IP/DNS name and load-balances traffic to the matching pods."),
		q(T, "Medium", "What are liveness and readiness probes?", "Readiness tells Kubernetes when a pod can receive traffic (it's removed from Service endpoints until ready). Liveness tells it when a container is stuck and must be restarted. Misconfigured liveness probes can cause restart loops, so keep them simple."),
	},
	"AWS": {
		q(T, "Medium", "Which AWS services would you use to host a scalable web app?", "Route 53 for DNS, CloudFront CDN, an Application Load Balancer, compute on ECS/EKS/EC2 Auto Scaling or Lambda, RDS/Aurora or DynamoDB for data, ElastiCache for caching, S3 for files, CloudWatch for logs/metrics, and IAM roles with least privilege."),
		q(T, "Easy", "What is the difference between S3 and EBS?", "S3 is object storage accessed over HTTP: virtually unlimited, highly durable, good for files, backups and static sites. EBS is block storage attached to a single EC2 instance like a disk, good for databases and OS volumes."),
	},
	"Azure": {
		q(T, "Medium", "What Azure services have you used to deploy applications?", "Mention what you've really used, e.g. App Service for web apps, Azure Functions for serverless, AKS for Kubernetes, Azure SQL/Cosmos DB for data, Blob Storage for files, Key Vault for secrets, and Azure DevOps or GitHub Actions for CI/CD."),
	},
	"GCP": {
		q(T, "Medium", "Name core GCP services for a web backend.", "Cloud Run or GKE for containers, Cloud Functions for event-driven code, Cloud SQL/Firestore/Spanner for data, Cloud Storage for files, Pub/Sub for messaging, and Cloud Logging/Monitoring for observability."),
	},
	"Kafka": {
		q(T, "Medium", "What are topics, partitions and consumer groups?", "A topic is a named stream of events split into partitions (ordered, append-only logs) for parallelism. Consumers in the same group split the partitions among themselves, so each message is processed by one consumer per group. Ordering is guaranteed only within a partition, so choose keys carefully."),
		q(T, "Hard", "How do you achieve exactly-once or idempotent processing with Kafka?", "Enable the idempotent producer, use transactions for read-process-write flows, and commit offsets only after successful processing. Most importantly, make consumers idempotent (dedupe by event ID or use upserts), since at-least-once delivery is the common default."),
	},
	"Microservices": {
		q("System Design", "Medium", "What are the pros and cons of microservices?", "Pros: independent deployments, team autonomy, scaling services separately, technology flexibility. Cons: distributed-system complexity (network failures, eventual consistency), harder debugging, the need for observability, CI/CD and API versioning. A modular monolith is often the better starting point."),
		q("System Design", "Hard", "How do services communicate, and how do you handle failures between them?", "Synchronously via REST/gRPC, or asynchronously via queues/events (Kafka, RabbitMQ). For failures use timeouts, retries with exponential backoff and jitter, circuit breakers, idempotency keys, and the outbox pattern for reliable event publishing."),
	},
	"REST APIs": {
		q(T, "Easy", "What makes an API RESTful? Explain common HTTP methods and status codes.", "Resources identified by URLs, stateless requests and standard HTTP methods: GET (read), POST (create), PUT/PATCH (update), DELETE. Status codes: 200 OK, 201 Created, 204 No Content, 400 Bad Request, 401 Unauthorized, 403 Forbidden, 404 Not Found, 409 Conflict, 500 Server Error."),
		q(T, "Medium", "How do you design pagination and versioning for an API?", "Pagination: cursor-based (stable, efficient for large sets) or limit/offset (simple). Return next-cursor metadata. Versioning: URL (/v1/) or header-based. Avoid breaking changes by only adding optional fields."),
	},
	"gRPC": {
		q(T, "Medium", "gRPC vs REST: when would you choose gRPC?", "gRPC uses HTTP/2 and Protocol Buffers: compact binary messages, strongly typed contracts, code generation and streaming. It's great for internal service-to-service calls with low latency. REST/JSON is simpler for public APIs and browsers."),
	},
	"GraphQL": {
		q(T, "Medium", "What problems does GraphQL solve, and what is the N+1 problem?", "Clients ask for exactly the fields they need in one request, which avoids over- and under-fetching. N+1 happens when resolving a list triggers one query per item; fix it with batching/caching (DataLoader)."),
	},
	"Git": {
		q(T, "Easy", "Difference between git merge and git rebase?", "Merge combines branches with a merge commit and preserves history as it happened. Rebase replays your commits on top of another branch for a linear history. Never rebase commits that others have already pulled."),
	},
	"CI/CD": {
		q(T, "Medium", "Describe a CI/CD pipeline you would set up.", "On every push: lint, unit tests, build, security scan, build/push a Docker image. On merge to main: deploy to staging automatically, run integration/smoke tests, then deploy to production (manual approval or automatic) with rollback via blue-green or canary releases."),
	},
	"Linux": {
		q(T, "Easy", "How do you find which process is using a port, or high CPU?", "Use `ss -tulpn | grep :8080` or `lsof -i :8080` for ports; `top`/`htop` for CPU and memory; `ps aux --sort=-%cpu | head`; and `journalctl -u service` or log files to see why."),
	},
	"Machine Learning": {
		q(T, "Medium", "Explain overfitting and how to prevent it.", "Overfitting is when a model learns noise in training data and performs poorly on new data (high training accuracy, low validation accuracy). Prevent it with more data, cross-validation, regularisation (L1/L2, dropout), simpler models, early stopping and feature selection."),
		q(T, "Medium", "Precision vs recall: when does each matter?", "Precision = TP/(TP+FP): of the predicted positives, how many were right. Recall = TP/(TP+FN): of the real positives, how many we found. Fraud or disease detection favours recall (don't miss cases); spam filtering favours precision (don't block good mail). F1 balances both."),
	},
	"Deep Learning": {
		q(T, "Medium", "What is backpropagation?", "The algorithm that computes gradients of the loss with respect to every weight by applying the chain rule backwards through the network. An optimiser (SGD, Adam) then updates the weights in the direction that reduces the loss."),
	},
	"LLMs": {
		q(T, "Medium", "What is RAG (retrieval-augmented generation) and why use it?", "RAG retrieves relevant documents (often via embeddings and a vector search) and passes them to the LLM as context, so answers are grounded in your own up-to-date data. It reduces hallucinations and avoids retraining the model."),
	},
	"Pandas": {
		q(T, "Easy", "How do you handle missing values in a DataFrame?", "Detect them with df.isna().sum(); drop with dropna() when few rows are affected; fill with fillna() (mean/median/mode, forward-fill for time series); or flag them with an indicator column. Choose based on why the data is missing."),
	},
	"Data Analysis": {
		q(T, "Medium", "Walk me through how you approach a new data analysis task.", "Clarify the business question and success metric; gather and understand the data; clean it (missing values, duplicates, outliers); explore with summaries and charts; analyse (segmentation, trends, tests); and present clear insights with a recommendation and limitations."),
	},
	"Power BI": {
		q(T, "Medium", "Difference between a calculated column and a measure in Power BI?", "A calculated column is computed row by row at refresh time and stored in the model (uses memory). A measure is computed at query time based on the current filter context, which makes it ideal for aggregations like totals and ratios. Prefer measures for aggregations."),
	},
	"Excel": {
		q(T, "Easy", "VLOOKUP vs XLOOKUP / INDEX-MATCH?", "VLOOKUP only searches the first column and returns columns to the right, and breaks when columns are inserted. INDEX-MATCH and XLOOKUP can look left, are more robust and faster on large ranges; XLOOKUP also has built-in not-found handling."),
	},
	"Selenium": {
		q(T, "Medium", "How do you handle flaky tests and waits in Selenium?", "Avoid Thread.sleep; use explicit waits (WebDriverWait with expected conditions). Use stable locators (data-test IDs), the Page Object Model, isolated test data, and retries only as a last resort after fixing root causes."),
	},
	"Unit Testing": {
		q(T, "Medium", "What makes a good unit test?", "Fast, isolated (mock external dependencies), deterministic, testing one behaviour with a clear name, and following Arrange-Act-Assert. Test edge cases and error paths, not just the happy path."),
	},
	"System Design": {
		q("System Design", "Hard", "Design a URL shortener.", "Requirements: create short links, redirect fast, high read volume. API: POST /shorten, GET /{code}. Generate codes with base62 of an ID from a sequence or a random ID with a collision check. Store code→URL in a key-value store/DB, cache hot codes in Redis, serve via CDN/load balancer, and add rate limiting and analytics asynchronously via a queue."),
		q("System Design", "Hard", "How would you scale a system from 1,000 to 1 million users?", "Add a load balancer and stateless app servers (horizontal scaling), cache aggressively (Redis/CDN), add DB read replicas and indexes then shard if needed, move slow work to queues/background workers, and add monitoring/alerting, autoscaling and rate limiting."),
	},
	"Data Structures": {
		q(T, "Medium", "When would you use a hash map vs a balanced tree vs a heap?", "Hash map: O(1) average lookups by key, unordered. Balanced tree (TreeMap): O(log n) with sorted order and range queries. Heap: O(1) access to min/max with O(log n) insert/remove, ideal for top-K and priority queues."),
		q(T, "Medium", "How do you detect a cycle in a linked list?", "Floyd's tortoise and hare: move one pointer one step and another two steps; if they ever meet there is a cycle. O(n) time, O(1) memory. To find the cycle start, reset one pointer to head and move both one step until they meet."),
	},
	"OOP": {
		q(T, "Medium", "Explain the SOLID principles briefly.", "Single responsibility (one reason to change), Open/closed (extend without modifying), Liskov substitution (subtypes must be usable as their base type), Interface segregation (small specific interfaces), and Dependency inversion (depend on abstractions, not concretions)."),
	},
	"Agile": {
		q(T, "Easy", "How does a Scrum sprint work in your team?", "Sprint planning picks prioritised backlog items, daily stand-ups sync progress and blockers, work is demoed at the sprint review, and the retrospective improves the process. Describe your real role: estimating stories, code reviews, demos."),
	},
	"Flutter": {
		q(T, "Medium", "Stateless vs Stateful widgets, and how do you manage state?", "StatelessWidget has no mutable state and rebuilds only when its inputs change; StatefulWidget keeps state in a State object and calls setState to rebuild. For app-wide state use Provider, Riverpod or BLoC to separate UI from business logic."),
	},
	"Spring Boot": {
		q(T, "Medium", "What does Spring Boot auto-configuration do?", "Based on the classpath and properties, Spring Boot configures beans automatically (e.g. a DataSource when a JDBC driver is present), with sensible defaults you can override in application.properties or with your own beans. Starters bundle the dependencies."),
	},
	"Django": {
		q(T, "Medium", "Explain Django's MVT architecture and the ORM N+1 issue.", "Model (data/ORM), View (request handling/logic), Template (presentation). N+1 queries happen when accessing related objects in a loop; fix with select_related (FK joins) and prefetch_related (many-to-many / reverse relations)."),
	},
	"HTML": {
		q(T, "Easy", "What is semantic HTML and why does it matter?", "Using elements that describe meaning (header, nav, main, article, button, label) rather than generic divs. It improves accessibility (screen readers), SEO and maintainability."),
	},
	"CSS": {
		q(T, "Easy", "Flexbox vs Grid?", "Flexbox is one-dimensional (a row or a column), great for aligning items in a toolbar or card. Grid is two-dimensional (rows and columns), great for page layouts. They're often combined."),
	},
}

var behavioral = []QA{
	q("Behavioral", "Medium", "Tell me about a challenging project and how you handled it.", "Use STAR: Situation (project and context from your résumé), Task (your responsibility), Action (2–3 specific things YOU did: technical decisions, collaboration), Result (measurable outcome: faster, fewer bugs, delivered on time). End with what you learned."),
	q("Behavioral", "Medium", "Describe a time you disagreed with a teammate or manager.", "Show respect and data-driven reasoning: explain the disagreement, how you listened and shared evidence (benchmarks, user impact), the compromise or decision reached, and the positive outcome for the project and relationship."),
	q("Behavioral", "Easy", "Tell me about a mistake you made and what you learned.", "Pick a real, moderate mistake (e.g. a bug that reached production). Take ownership, explain how you fixed it quickly, and, most importantly, the process change you introduced (tests, checklist, monitoring) so it doesn't happen again."),
	q("Behavioral", "Medium", "How do you handle tight deadlines or multiple priorities?", "Clarify priorities with stakeholders, break work into small deliverables, communicate early about risks and trade-offs (scope vs time), and focus on the most valuable items first. Give a concrete example where you delivered under pressure."),
	q("Behavioral", "Easy", "How do you keep your skills up to date?", "Mention concrete habits: courses or certifications you've done, side projects, documentation/blogs you follow, and recent things you learned, ideally ones relevant to this job's tech stack."),
}

var hr = []QA{
	q("HR", "Easy", "Tell me about yourself.", "90-second structure: present (current role and 2–3 key skills that match this job), past (most relevant experience/achievement with a number), future (why this role at this company is the logical next step). Practise it out loud."),
	q("HR", "Easy", "What are your strengths and weaknesses?", "Strengths: pick 2 that match the job description and back each with an example. Weakness: a real but non-critical one, plus what you're actively doing to improve (e.g. 'I used to over-polish code; now I time-box and get early feedback')."),
	q("HR", "Easy", "Where do you see yourself in 5 years?", "Show ambition aligned with the company: growing deeper in the role's core skills, taking more ownership (leading features, mentoring), and contributing to the company's growth, without implying you'll leave soon."),
	q("HR", "Medium", "What are your salary expectations?", "Research the market range for the role and city (Glassdoor, AmbitionBox, LinkedIn). Give a range based on your skills and current package, and say you're flexible depending on the overall role and benefits."),
	q("HR", "Easy", "Do you have any questions for us?", "Always ask 2–3: What does success look like in the first 90 days? What are the team's biggest current challenges? How is the team structured, and what does the interview process look like from here?"),
}
