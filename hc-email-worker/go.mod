module hc-email-worker

go 1.24.4

require (
	github.com/joho/godotenv v1.5.1
	hc-commons v0.0.0-00010101000000-000000000000
	hc-utilities v0.0.0-00010101000000-000000000000
)

require github.com/streadway/amqp v1.1.0 // indirect

replace hc-utilities => ../hc-utilities

replace hc-commons => ../hc-commons
