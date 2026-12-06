# Human in the loop

API example

start api:
```bash
go run ./cmd/09-human-in-the-loop web api
```

delete a session:
```
curl -s -X DELETE "http://localhost:8080/api/apps/hitl_simple/users/user_1/sessions/sess_1"
```

create a session:
```
curl -s -X POST "http://localhost:8080/api/apps/hitl_simple/users/user_1/sessions/sess_1"
```

start workflow and pause at "ask":
```
curl -s -X POST "http://localhost:8080/api/run" \
  -H "Content-Type: application/json" \
  -d '{
    "appName": "hitl_simple",
    "userId": "user_1",
    "sessionId": "sess_1",
    "newMessage": {
      "role": "user",
      "parts": [{ "text": "hi from curl" }]
    },
    "streaming": false
  }'|jq
```

resume with the "ask_name-<interrupt ID>"
```
curl -s -X POST "http://localhost:8080/api/run" \
  -H "Content-Type: application/json" \
  -d '{
    "appName": "hitl_simple",
    "userId": "user_1",
    "sessionId": "sess_1",
    "newMessage": {
      "role": "user",
      "parts": [
        {
          "functionResponse": {
            "id": "ask_name-61fa8191-98b9-40b4-b08c-9ada50ce8d10",
            "name": "adk_request_input",
            "response": { "result": "Alice" }
          }
        }
      ]
    },
    "streaming": false
  }' | jq
```
