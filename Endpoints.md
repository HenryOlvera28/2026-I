## API Endpoints

### Authentication

#### POST `/api/auth/register`
> Request body
```json
{
    "name": "string",
    "email": "string",
    "password": "string",
    "avatar_url": "string (optional)"
}
```
> Response body
```json
{
    "user_id": 1,
    "user_name": "string",
    "avatar_url": "string"
}
```
> Status Codes
- 201 Created
- 400 Bad Request
- 409 Conflict

#### POST `/api/auth/login`
> Request body
```json
{
    "email": "string",
    "password": "string"
}
```
> Response body
```json
{
    "user_id": 1,
    "user_name": "string",
    "avatar_url": "string"
}
```
> Status Codes
- 200 OK
- 400 Bad Request
- 401 Unauthorized

### Movies

#### GET `/api/movies`
> Query parameters
- `page` (number, optional, default: 1)
- `page_size` (number, optional, default: 12)
> Response body
```json
{
    "items": [
        {
            "id": 1,
            "name": "string",
            "description": "string",
            "release_date": "2026-02-01T00:00:00Z",
            "genre_tag": "string",
            "cover_url": "string",
            "rating": number
        }
    ],
    "page": 1,
    "page_size": 12,
    "total_items": 12,
    "total_pages": 1
}
```
> Status Codes
- 200 OK

#### GET `/api/movies/{id}`
> Path parameters
- `id` (number) - movie ID

> Response body
```json
{
    "id": 1,
    "name": "string",
    "description": "string",
    "release_date": "2026-02-01T00:00:00Z",
    "genre_tag": "string",
    "cover_url": "string",
    "rating": number
}
```
> Status Codes
- 200 OK
- 400 Bad Request
- 404 Not Found

#### GET `/api/movies/{id}/showtimes`
> Path parameters
- `id` (number) - movie ID

> Response body
```json
{
    "movie_id": 1,
    "showtimes": [
        {
            "date": "2026-02-10",
            "regular": [
                {"time": "15:30", "type": "available"|"over"|"cancelled"},
                {"time": "18:00", "type": "available"|"over"|"cancelled"},
                {"time": "20:45", "type": "available"|"over"|"cancelled"}
            ],
            "vip": [
                {"time": "17:00", "type": "available"|"over"|"cancelled"},
                {"time": "21:30", "type": "available"|"over"|"cancelled"}
            ]
        },
        {
            "date": "2026-02-11",
            "regular": [
                {"time": "16:00", "type": "available"|"over"|"cancelled"},
                {"time": "19:00", "type": "available"|"over"|"cancelled"}
            ],
            "vip": [
                {"time": "22:00", "type": "available"|"over"|"cancelled"}
            ]
        }
    ]
}
```
> Status Codes
- 200 OK
- 400 Bad Request
- 404 Not Found

## Candidate Tasks (Required API Endpoints)

> The following endpoints are **NOT implemented** in the starter code and must be implemented by the candidate.

### Comments

#### GET `/api/movies/{id}/comments`

> Path parameters

* `id` (number) - movie ID

> Query parameters

* `sort` (string, optional, default: `published_at`)
  Allowed: `published_at`
* `order` (string, optional, default: `desc`)
  Allowed: `asc` | `desc`

> Response body

```json
{
    "items": [
        {
            "id": 1,
            "movie_id": 1,
            "user_id": 10,
            "text": "string",
            "published_at": "2026-02-10T21:30:00Z"
        }
    ]
}
```

> Status Codes

* 200 OK
* 400 Bad Request
* 404 Not Found

---

#### POST `/api/movies/{id}/comments`

> Path parameters

* `id` (number) - movie ID

> Request body

```json
{
    "user_id": 10,
    "text": "string"
}
```

> Response body

```json
{
    "id": 1,
    "movie_id": 1,
    "user_id": 10,
    "text": "string",
    "published_at": "2026-02-10T21:30:00Z"
}
```

> Status Codes

* 201 Created
* 400 Bad Request
* 404 Not Found

---

### Ratings

#### POST `/api/movies/{id}/rating`

> Path parameters

* `id` (number) - movie ID

> Request body

```json
{
    "user_id": 10,
    "value": 1
}
```

> Notes

* `value` must be between `1` and `5`.

> Response body

```json
{
    "movie_id": 1,
    "user_id": 10,
    "value": 5,
    "rated_at": "2026-02-10T21:35:00Z",
    "movie_rating": 4
}
```

> Status Codes

* 200 OK
* 400 Bad Request
* 404 Not Found

---

## Bonus (Optional)

> Implement only if you want to include extra points.

### Favorites

#### POST `/api/users/{userId}/favorites/{movieId}`

> Path parameters

* `userId` (number) - user ID
* `movieId` (number) - movie ID

> Response body

```json
{
    "user_id": 10,
    "movie_id": 1
}
```

> Status Codes

* 201 Created
* 400 Bad Request
* 404 Not Found
* 409 Conflict

---

#### DELETE `/api/users/{userId}/favorites/{movieId}`

> Path parameters

* `userId` (number) - user ID
* `movieId` (number) - movie ID

> Status Codes

* 204 No Content
* 400 Bad Request
* 404 Not Found

---

#### GET `/api/users/{userId}/favorites`

> Path parameters

* `userId` (number) - user ID

> Response body

```json
{
    "items": [
        {
            "id": 1,
            "name": "string",
            "description": "string",
            "release_date": "2026-02-01T00:00:00Z",
            "genre_tag": "string",
            "cover_url": "string",
            "rating": 4
        }
    ]
}
```

> Status Codes

* 200 OK
* 400 Bad Request
* 404 Not Found
