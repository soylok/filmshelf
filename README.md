# FilmShelf

FilmShelf is a simple learning project built with Go and PostgreSQL. Anyone can browse the movie catalog. The API uses a session cookie for authentication and requires the admin role to change the catalog.

All endpoints use the `/api/v1` prefix.

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| POST | `/register` | Public | Create a user account. |
| POST | `/login` | Public | Sign in with an email and password and set the session cookie. |
| POST | `/logout` | Public | Clear the cookie and end the session if one exists. |
| GET | `/me` | Signed in | Get the current user's profile. |
| GET | `/movies` | Public | List movies with search, filters, sorting, and pagination. |
| GET | `/movies/{id}` | Public | Get movie details, including genres, directors, and countries. |
| POST | `/movies` | Admin | Add a movie. |
| PATCH | `/movies/{id}` | Admin | Update selected movie fields or relationships. |
| DELETE | `/movies/{id}` | Admin | Delete a movie and its poster. |
| GET | `/movies/{id}/poster` | Public | Get the poster image. |
| PUT | `/movies/{id}/poster` | Admin | Upload or replace a JPEG or PNG poster. |
| DELETE | `/movies/{id}/poster` | Admin | Remove the poster. |
| GET | `/genres` | Public | List genres. |
| POST | `/genres` | Admin | Add a genre. |
| DELETE | `/genres/{id}` | Admin | Delete a genre. |
| GET | `/directors` | Public | List directors. |
| POST | `/directors` | Admin | Add a director. |
| DELETE | `/directors/{id}` | Admin | Delete a director. |
| GET | `/countries` | Public | List countries and their two-letter codes. |
