**Dashboard Service Test Documentation**
========================================

**1\. GetCountryRevenue Tests**
-------------------------------

**Service method:** GetCountryRevenue(ctx context.Context, page, limit int, country string)

**Purpose:** Fetch paginated country-level revenue data, optionally filtered by country.

### **Test Cases**

1.  **TestGetCountryRevenue\_WithoutFilter\_Success**
    
    *   **Scenario:** Retrieve all country revenue records without applying a country filter.
        
    *   **Setup:** Mock COUNT(\*) and SELECT \* queries returning multiple rows.
        
    *   **Assertions:** No error; correct pagination (Page, Limit) and TotalCount; correct HasMore; data structure matches CountryRevenueResponse.
        
2.  **TestGetCountryRevenue\_WithCountryFilter\_Success**
    
    *   **Scenario:** Retrieve revenue records for a specific country.
        
    *   **Setup:** Mock queries with WHERE LOWER(country) = LOWER($1).
        
    *   **Assertions:** No error; correct TotalCount; filtered data returned.
        
3.  **TestGetCountryRevenue\_Pagination**
    
    *   **Scenario:** Validate correct behavior with pagination.
        
    *   **Setup:** Mock count query and data query for second page with 3 items per page.
        
    *   **Assertions:** Correct Page, Limit, HasMore; returned data length matches page size.
        
4.  **TestGetCountryRevenue\_EmptyResult**
    
    *   **Scenario:** No data exists for the requested country.
        
    *   **Setup:** Mock count query returning 0 and empty result set.
        
    *   **Assertions:** No error; TotalCount = 0; HasMore = false; empty slice returned.
        
5.  **TestGetCountryRevenue\_DatabaseError**
    
    *   **Scenario:** Database returns an error.
        
    *   **Setup:** Mock count query to return an error.
        
    *   **Assertions:** Error returned; result is nil.
        
6.  **TestGetCountryRevenue\_ContextCancellation**
    
    *   **Scenario:** Context is cancelled before query executes.
        
    *   **Setup:** Mock query returns context.Canceled.
        
    *   **Assertions:** Error returned; result is nil.
        
7.  **TestGetCountryRevenue\_HasMoreCalculation**
    
    *   **Scenario:** Validate HasMore calculation for various page/limit combinations.
        
    *   **Setup:** Parameterized tests with total count, page, and limit.
        
    *   **Assertions:** HasMore computed correctly; TotalCount correct.
        

**2\. GetTopProducts Tests**
----------------------------

**Service method:** GetTopProducts(ctx context.Context, limit int, category string)

**Purpose:** Fetch top products based on popularity, optionally filtered by category.

### **Test Cases**

1.  **TestGetTopProducts\_Success**
    
    *   **Scenario:** Retrieve top products without a category filter.
        
    *   **Setup:** Mock query ORDER BY popularity\_rank LIMIT $1.
        
    *   **Assertions:** No error; returned slice length matches mock; data fields correct.
        
2.  **TestGetTopProducts\_WithCategoryFilter\_Success**
    
    *   **Scenario:** Retrieve top products filtered by a category.
        
    *   **Setup:** Mock query with WHERE LOWER(category) = LOWER($1).
        
    *   **Assertions:** No error; filtered products only; data fields correct.
        
3.  **TestGetTopProducts\_DatabaseError**
    
    *   **Scenario:** Database query fails.
        
    *   **Setup:** Mock query returns error.
        
    *   **Assertions:** Error returned; result is nil.
        

**3\. GetMonthlySales Tests**
-----------------------------

**Service method:** GetMonthlySales(ctx context.Context, yearFilter string)

**Purpose:** Retrieve monthly sales data optionally filtered by year.

### **Test Cases**

1.  **TestGetMonthlySales\_Success**
    
    *   **Scenario:** Retrieve all monthly sales without year filter.
        
    *   **Setup:** Mock SELECT \* FROM dashboard\_monthly\_sales ORDER BY sort\_date DESC.
        
    *   **Assertions:** No error; data slice matches mock; fields correct.
        
2.  **TestGetMonthlySales\_WithYearFilter\_Success**
    
    *   **Scenario:** Retrieve sales filtered by year.
        
    *   **Setup:** Mock query WHERE month LIKE ? with year prefix.
        
    *   **Assertions:** No error; filtered data only.
        
3.  **TestGetMonthlySales\_DatabaseError**
    
    *   **Scenario:** Query fails.
        
    *   **Setup:** Mock query returns error.
        
    *   **Assertions:** Error returned; result is nil.
        

**4\. GetTopRegions Tests**
---------------------------

**Service method:** GetTopRegions(ctx context.Context, limit int, country string)

**Purpose:** Fetch top regions based on revenue, optionally filtered by country.

### **Test Cases**

1.  **TestGetTopRegions\_Success**
    
    *   **Scenario:** Retrieve top regions without country filter.
        
    *   **Setup:** Mock query ORDER BY revenue\_rank LIMIT $1.
        
    *   **Assertions:** No error; returned slice matches mock; fields correct.
        
2.  **TestGetTopRegions\_WithCountryFilter\_Success**
    
    *   **Scenario:** Retrieve top regions filtered by country.
        
    *   **Setup:** Mock query WHERE LOWER(country) = LOWER($1).
        
    *   **Assertions:** No error; filtered data only; fields correct.
        
3.  **TestGetTopRegions\_DatabaseError**
    
    *   **Scenario:** Query fails.
        
    *   **Setup:** Mock query returns error.
        
    *   **Assertions:** Error returned; result is nil.
        

**General Notes**
-----------------

*   **Database mocking:** All tests use sqlmock with GORM PostgreSQL driver.
    
*   **Assertions:** Use testify/assert to validate results and check mock.ExpectationsWereMet().
    
*   **Error scenarios:** All service methods properly propagate database errors.
    
*   **Context handling:** For methods that may run under context cancellation, test cancelled context behavior.
    

**How to Run Tests**
--------------------

Use the following commands to run the unit tests:

1.  Run all tests in the services package:
    
`   go test ./services -v   `

2.  Run only GetTopProducts tests:

`   go test ./services -run GetTopProducts -v   `

3.  Run only GetMonthlySales tests:
    
`   go test ./services -run GetMonthlySales -v   `

4.  Run only GetTopRegions tests:
    
`   go test ./services -run GetTopRegions -v   `

