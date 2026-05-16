CREATE TABLE Tasks (
    Id INT PRIMARY KEY IDENTITY(1,1),
    Title NVARCHAR(100),
    Description NVARCHAR(MAX),
    Status NVARCHAR(30),
    CreatedAt DATETIME DEFAULT GETDATE()
);
