# Application README

A Go-based application designed to handle large-scale CSV data processing with database integration and API endpoints.

## Features

- Large CSV data processing (supports 5M+ records)
- Database integration with materialized views
- RESTful API endpoints
- Authentication middleware
- Rate limiting capabilities
- Comprehensive logging
- Redis configuration support

## Prerequisites

- Go 1.23.0 installed
- Database system (PostgreSQL/MySQL/etc.)
- Redis (optional, for caching)
- Postman (for API testing)

## Quick Start

### Step 1: Environment Configuration
Update the credentials in the `app.env` file located in the main working directory with your correct database and service configurations.

```bash
# Example app.env structure
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=your_database
# Add other required environment variables
```

### Step 2: CSV Data Preparation
Place your 5 million record CSV file in the `/etl/csv/` directory.

### Step 3: Install Dependencies
Run the following command to install all required Go modules:

```bash
go mod tidy
```

### Step 4: Run the Application
Start the application using:

```bash
go run main.go
```

### Step 5: Load CSV Data
To load the CSV data into the database:
1. Import the provided Postman collection
2. Execute the `manual etl trigger` endpoint to initiate the ETL process

## Project Structure

```
├── main.go                      # Application entry point
├── app.env                      # Environment variables configuration
├── testcase-documentation.md    # Test case reference documentation
├── configs/                     # Environment variable mappings
├── routes/                      # API route definitions and handlers
├── database/                    # Database connection and configuration
│   ├── connection files
│   ├── materialized views (init/update functions)
│   └── redis configuration
├── dto/                         # Data Transfer Objects by service
├── etl/                         # ETL related files
│   └── csv/                     # CSV files directory
├── logger/                      # Global logger initialization
├── middleware/                  # Application middlewares
│   ├── authentication
│   └── rate limiting
├── models/                      # Data model structures
│   ├── User model
│   ├── ETL model
│   └── Transaction (CSV) model
└── services/                    # Business logic layer
```

## Directory Details

### `/configs`
Contains all environment variable mappings and configuration management.

### `/routes`
Defines all API endpoints and their corresponding handlers.

### `/database`
- Database connection management
- Materialized views initialization and update functions
- Redis configuration (can be added - configurations done)

### `/dto`
Data Transfer Objects organized by service requirements for clean data handling between layers.

### `/etl`
Houses CSV files.

### `/logger`
Global logger variable initialization for consistent logging across the application.

### `/middleware`
- **Auth middleware**: Handle authentication logic
- **Rate limiter middleware**: Traffic control (can be added)

### `/models`
Defines the core data structures:
- User model
- ETL model  
- Transaction (CSV) model

### `/services`
Contains the business logic layer with service implementations.

## Testing

For comprehensive test case execution and documentation, refer to the `testcase-documentation.md` file included in the project root.

## API Usage

Import the provided Postman collection to access all available endpoints. The collection includes:
- Authentication endpoints
- Data processing triggers
- CRUD operations
- Health checks

## Environment Variables

Ensure the following variables are properly configured in your `app.env` file:
- Database connection parameters
- Authentication secrets
- API configuration
- Logging levels
- Service-specific settings

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Verify database credentials in `app.env`
   - Ensure database server is running
   - Check network connectivity

2. **CSV Processing Errors**
   - Verify CSV file is placed in `/etl/csv/` directory
   - Check file format and encoding
   - Ensure sufficient disk space

3. **Dependency Issues**
   - Run `go mod tidy` to resolve module dependencies
   - Check Go version compatibility

## Contributing

1. Follow the existing project structure
2. Add tests for new features
3. Update documentation as needed
4. Ensure code follows Go best practices

## Support

For additional support or questions, please reach out to me through `wanuja18@gmail.com`.