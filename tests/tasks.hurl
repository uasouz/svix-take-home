# -------------------------------------------------------
# Create a webhook task that fires against the Svix play endpoint
# -------------------------------------------------------

POST http://localhost:5942/tasks
Content-Type: application/json
{
  "type": "webhook",
  "url": "https://play.svix.com/in/e_PR3UwBQMWbC0UHgR0TeY6e7tPtk/",
  "body": { "event": "test.scheduled", "message": "hello from scheduler" },
  "execute_at": 0
}
HTTP 201
[Asserts]
jsonpath "$.data.id" isString
jsonpath "$.data.type" == "webhook"
[Captures]
webhook_task_id: jsonpath "$.data.id"

# -------------------------------------------------------
# Create a hash task
# -------------------------------------------------------

POST http://localhost:5942/tasks
Content-Type: application/json
{
  "type": "hash",
  "secret": "super-secret-value",
  "execute_at": 0
}
HTTP 201
[Asserts]
jsonpath "$.data.id" isString
jsonpath "$.data.type" == "hash"
[Captures]
hash_task_id: jsonpath "$.data.id"

# -------------------------------------------------------
# List all tasks
# -------------------------------------------------------

GET http://localhost:5942/tasks
HTTP 200
[Asserts]
jsonpath "$.data" count >= 2

# -------------------------------------------------------
# Get the webhook task by id
# -------------------------------------------------------

GET http://localhost:5942/tasks/{{webhook_task_id}}
HTTP 200
[Asserts]
jsonpath "$.data.id" == {{webhook_task_id}}
jsonpath "$.data.type" == "webhook"

# -------------------------------------------------------
# Get the hash task by id
# -------------------------------------------------------

GET http://localhost:5942/tasks/{{hash_task_id}}
HTTP 200
[Asserts]
jsonpath "$.data.id" == {{hash_task_id}}
jsonpath "$.data.type" == "hash"

# -------------------------------------------------------
# Delete the hash task
# -------------------------------------------------------

DELETE http://localhost:5942/tasks/{{hash_task_id}}
HTTP 200
[Asserts]
jsonpath "$.data" == "task deleted"

# -------------------------------------------------------
# Create a webhook task scheduled in the future (60s from now)
# Verify it exists, then clean up
# -------------------------------------------------------

POST http://localhost:5942/tasks
Content-Type: application/json
{
  "type": "webhook",
  "url": "https://play.svix.com/in/e_PR3UwBQMWbC0UHgR0TeY6e7tPtk/",
  "body": { "event": "test.future", "message": "scheduled for later" },
  "execute_at": 9999999999
}
HTTP 201
[Captures]
future_task_id: jsonpath "$.data.id"

GET http://localhost:5942/tasks/{{future_task_id}}
HTTP 200
[Asserts]
jsonpath "$.data.id" == {{future_task_id}}

DELETE http://localhost:5942/tasks/{{future_task_id}}
HTTP 200
