# Cars API Service

RESTful API service for managing car listings with image support and caching capabilities.

## Authentication

All API endpoints require authentication via `X-API-Key` header.

## API Endpoints

### Cars

- `GET /api/cars` - Retrieve all cars with caching
- `POST /api/cars/new` - Create a new car listing
- `PATCH /api/car/{id}` - Update car details
- `DELETE /api/car/{id}` - Delete a car listing

### Images

- `POST /api/images` - Add image to car
    - Required fields: `carId`, `url`
    - Optional: `order`
- `DELETE /api/images` - Delete image by ID or URL
    - Required: either `id` or `url`

## Installation

1. Ensure Go 1.24.5 is installed
2. Clone the repository
3. Install dependencies:
