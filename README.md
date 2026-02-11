## Technical Challenge: Cinema Reviews

### Purpose

Build a small full-stack prototype using a provided Go backend and a frontend built from scratch with Angular + PrimeNG. We will evaluate your ability to implement functionality end-to-end, your code clarity, UI/UX decisions, and your understanding of the solution you deliver.

You may use AI tools if you want, but you must understand what you implement. We will ask questions about your delivered code and decisions.

### Important Notes

* This is not a production-grade authentication exercise.
* No security/session persistence is required.
* Login is “in-memory” for the frontend: if you refresh the page or switch tabs, it is fine to lose the session state.

---

## What you receive (Backend base)

A Go project is provided and can be started with a single command. The backend includes endpoints to:

* Retrieve a paginated list of movies (each movie includes a cover image URL and the current average rating).
* Retrieve movie details.
* Retrieve showtimes (schedules) for a movie.
* Register a user.
* Login (validates email/password and returns user data).

Some endpoints are intentionally incomplete and must be implemented by you (see below).

---

## Required Features

### 1) Single-page UI layout

Your frontend should be a single screen with overlays (dialogs/sidebars/panels). Routing is not required.

#### Top Navbar

* Two buttons:

  * **Login** (opens a modal dialog)
  * **Register** (opens a modal dialog)

#### After login

* Hide the Login/Register buttons.
* Show a user icon on the navbar (either:

  * the initial letter of the user name, or
  * the user avatar URL if available).
* Clicking the user icon shows a small menu with:

  1. **View Favorites**
  2. **Logout** (clears the in-memory user state)

> Note: Keeping the session active across refresh/tabs is NOT required.

---

### 2) Movies list (cards + pagination)

Below the navbar, display a paginated list of movie cards. Each card should show:

* Movie cover image (URL provided by the backend)
* Movie name/title
* Average rating (already provided by the backend)
* A **Favorite** button (disabled if the user is not logged in)
* Movie description should NOT be shown fully on the card; instead, show it on hover using a tooltip.

---

### 3) Movie detail section (inside the same page)

When clicking a movie card, show a detail section below the list (same page), including:

* Cover image
* Title
* Full description
* Average rating
* Favorite button
* A button to view schedules/showtimes:

  * Use a panel/accordion to display showtimes from the backend.
  * Each showtime includes:

    * date/time (Ecuador time format sent by backend)
    * status tag (available / over / cancelled)
    * VIP tag (VIP / non-VIP)

---

### 4) Comments

In the movie detail section:

* Display a “Comments” section with a simple list of comments (flat list, no replies).
* Add a sorter option for comments:

  * Sort by **published_at**
  * Asc / Desc
* Add a text area input at the bottom of the comments section:

  * Visually limited to a maximum of 2 lines
  * “Send” button to post the comment
  * Commenting must be disabled if no user is logged in.

---

### 5) Rating (1–5 stars)

In the movie detail section:

* Allow logged-in users to rate the movie using a star control (1–5).
* Rating must be disabled if no user is logged in.
* Ratings are integers from 1 to 5.

---

## Backend Implementation Required (What you must implement)

The base backend includes placeholders for some endpoints. You must implement:

1. **Get comments for a movie** (including sorting by published_at and asc/desc)
2. **Add a comment to a movie** (only if the frontend provides a userId)
3. **Rate a movie** (1–5 integer)

---

## Optional (Bonus)

These items are optional and should only be implemented if you have enough time:

### Bonus A) Favorites feature

* Enable favorites functionality:

  * Add/remove a movie from favorites for the current user.
  * “View Favorites” should open a sidebar/drawer.
  * Favorites list in the sidebar should show (no cover image required):

    * movie name
    * description truncated to max 3 lines + tooltip to show full description
    * average rating

### Bonus B) Comment replies

* Add the ability to reply to comments (threaded).
  This is not required and should only be attempted if everything else is completed.

---

## Deliverable

* Source code for frontend and backend.
* A short README explaining:

  * How to run the backend and frontend
  * Which required features are completed
  * Which optional features (if any) are completed
  * Any trade-offs or known limitations

---

## UI Suggestions (optional)

You may use PrimeNG components such as:

* Dialog, Sidebar/Drawer, Tooltip, Rating, Panel/Accordion, Card, Paginator, Menu, Toast
