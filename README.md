# Football Youth Academy

Backend service for football youth development: player eligibility, training cycles, fixtures, assessments, coach certification, school coordination and safeguarding. The service uses SQLite through database/sql for local deployment, versioned migrations, transaction-scoped workflows, revocable sessions and cancellable workers.

Run with go run ./cmd/server. Health is available at /healthz; readiness is /readyz. Set DATABASE_DSN and ADDRESS through the environment.

