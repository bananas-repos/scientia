# Read

Read entries by creating a `GET` request.

## All entries

```
GET http://your-domain.tld/path/to/scientia/read.php?p=list
Content-Type: application/json; charset=utf-8
Accept: application/json
HTTP_X_ASL: "YOUR-KEY"
```

### Response

`<TEXT>` is the first 100 chars of the entry.

```
{
    "data":
        [
            {"ident":"C2yv","date":"2026-12-21","body":"<TEXT>"},
            {"ident":"DCXZ","date":"2026-11-11","body":"<TEXT>"}
        ],
    "message": "<STRING>",
    "status": HTTP-STATUS-CODE
}
        
```



## Entry by id

Retrive the full entry by requesting it with the ID. The return json is similar to the list
response, but with only one entry.

```
GET http://your-domain.tld/path/to/scientia/read.php?p=entry&id=<ENTRY-ID>
Content-Type: application/json; charset=utf-8
Accept: application/json
HTTP_X_ASL: "YOUR-KEY"
```

### Response

`<TEXT>` complete body of the entry.

```
{
    "data":
        [
            {"ident":"C2yv","date":"2026-12-21","body":"<TEXT>"}
        ],
    "message": "<STRING>",
    "status": HTTP-STATUS-CODE
}
```

# Create

Create an entry by sending a `POST` request.

```
POST http://your-domain.tld/path/to/scientia/add.php
Content-Type: application/json; charset=utf-8
Accept: application/json

{
	"asl": "YOUR-KEY",
	"data": "TEXT DATA TO BE SAVED"
}
```

## Response success

```
Content-Type: application/json
{
	"message": "http://example.tld/2022/03/26/DFzn",
	"status": 200
}
```

## Response failure

```
Content-Type: application/json
{
	"message": "Something went wrong.",
	"status": 500
}
```

# Update

Update the content of the given ID with the data provided in the `PUT` request. This will OVEWRITE the contents!

## PUT Request

```
PUT http://your-domain.tld/path/to/scientia/add.php
Content-Type: application/json; charset=utf-8
Accept: application/json

{
	"asl": "YOUR-KEY",
	"data":
	    {
	        "ident":"ENTRY ID",
	        "body":"ENTRY TEXT"
        }
}
```

## Response success

```
Content-Type: application/json
{
	"message": "Success",
	"status": 200
}
```

## Response failure

```
Content-Type: application/json
{
	"message": "Something went wrong.",
	"status": 500
}
```
