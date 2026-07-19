# Pro-level

This section is focused on production-grade Go engineering and backend systems. It teaches architecture, operations, security, observability, and deployment so you can build reliable, scalable, and maintainable applications.

## Learning overview

Use this section to move from code to production-ready systems. It covers:

- Clean and hexagonal architecture for maintainable Go services
- Project structure, configuration, and dependency management
- Logging, observability, metrics, and distributed tracing
- Authentication, authorization, and secure API design
- Database access, caching, and messaging systems
- Performance optimization, load testing, and reliability
- Containerization, CI/CD, and cloud-native deployment patterns

## Topic index

- [ ] [01.clean-architecture](01.clean-architecture.md) – Layered architecture and separation of concerns
- [ ] [02.hexagonal-architecture](02.hexagonal-architecture.md) – Ports, adapters, and external boundaries
- [ ] [03.project-structure](03.project-structure.md) – Repository layout and package organization
- [ ] [04.configuration-management](04.configuration-management.md) – Environment-first configuration and secrets
- [ ] [05.logging](05.logging.md) – Structured logging and log levels
- [ ] [06.observability](06.observability.md) – Tracing, metrics, and health checks
- [ ] [07.metrics](07.metrics.md) – Metrics collection and monitoring patterns
- [ ] [08.tracing](08.tracing.md) – Distributed tracing and request flows
- [ ] [09.authentication](09.authentication.md) – Authentication flows and credential handling
- [ ] [10.authorization](10.authorization.md) – Access control and permissions
- [ ] [11.jwt](11.jwt.md) – JWT token generation and validation
- [ ] [12.middlewares](12.middlewares.md) – HTTP middleware and request pipelines
- [ ] [13.rest-api](13.rest-api.md) – Designing and building RESTful services
- [ ] [14.graphql](14.graphql.md) – GraphQL schema, queries, and servers
- [ ] [15.database-design](15.database-design.md) – Database modeling and migration patterns
- [ ] [16.sql](16.sql.md) – SQL querying, transactions, and prepared statements
- [ ] [17.gorm](17.gorm.md) – ORM usage and data access abstractions
- [ ] [18.redis](18.redis.md) – Caching, session storage, and fast key-value access
- [ ] [19.caching](19.caching.md) – Cache design and performance tradeoffs
- [ ] [20.message-queues](20.message-queues.md) – Messaging patterns and queue design
- [ ] [21.kafka](21.kafka.md) – Kafka event streaming and consumer groups
- [ ] [22.rabbitmq](22.rabbitmq.md) – RabbitMQ patterns and asynchronous messaging
- [ ] [23.rate-limiting](23.rate-limiting.md) – API throttling and traffic control
- [ ] [24.performance](24.performance.md) – Profiling, tuning, and optimization strategies
- [ ] [25.load-testing](25.load-testing.md) – Load testing and resilience validation
- [ ] [26.security](26.security.md) – Secure coding, input validation, and hardening
- [ ] [27.testing-strategies](27.testing-strategies.md) – Integration tests, end-to-end tests, and automation
- [ ] [28.cicd](28.cicd.md) – CI/CD workflows and release automation
- [ ] [29.docker](29.docker.md) – Containerizing Go applications
- [ ] [30.kubernetes](30.kubernetes.md) – Kubernetes deployment and orchestration basics
- [ ] [31.cloud-native](31.cloud-native.md) – Cloud-native patterns and service design
- [ ] [32.microservices](32.microservices.md) – Microservice architecture and service boundaries
- [ ] [33.distributed-systems](33.distributed-systems.md) – Distributed system fundamentals and consistency models
- [ ] [34.production-debugging](34.production-debugging.md) – Troubleshooting, logs, and incident response

## Suggested projects

For the practice track, see [35.challenges](35.challenges.md) and [36.projects](36.projects.md).

- **Go microservice with PostgreSQL**: Build a REST API service with clean architecture, database access, configuration management, and structured logging.
- **Event-driven service with Redis/Kafka**: Create a service that publishes and consumes events, caches results, and includes observability hooks for monitoring and tracing.
