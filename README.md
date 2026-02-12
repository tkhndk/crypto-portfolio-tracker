# CryptoPortfolio Service


Features
- Real-time Price Tracking: Integrated with CoinGecko API for live asset valuation.
- MSSQL Integration: Persistent storage for your assets.
- Portfolio Analytics: Automatically calculates Total Cost, Total Value, and PnL (Profit and Loss).

Tech Stack
- Language: Go (Golang)
- Database: Microsoft SQL Server
- External API: CoinGecko API

Database Setup
To run this project, create a table in your MSSQL database:
```sql
CREATE TABLE Assets (
    ID INT IDENTITY(1,1) PRIMARY KEY,
    Symbol NVARCHAR(10) NOT NULL,
    Amount FLOAT NOT NULL,
    BuyPrice FLOAT NOT NULL,
    CoinGeckoID NVARCHAR(100) NOT NULL
);
```
Configuration
Before running the application, you must update the connection string in main.go to match your local MSSQL server settings:
1. Open main.go.
2. Find the connString variable.
3. Replace the placeholders(YOUR_USERNAME and YOUR_PASSWORD) with your actual database credentials:
   connString := "sqlserver://YOUR_USERNAME:YOUR_PASSWORD@localhost:1433?database=YOUR_DB_NAME"
