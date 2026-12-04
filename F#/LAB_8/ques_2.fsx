
#r "nuget: Microsoft.Data.Sqlite, 8.0.0"
#r "nuget: MongoDB.Driver, 2.28.0"

open System
open Microsoft.Data.Sqlite
open MongoDB.Driver

// Student class
type Student() =
    member val StudentId = 0 with get, set
    member val Name = "" with get, set
    member val Age = 0 with get, set


// ==========================================
// PART 1: SQLITE DATABASE
// ==========================================

printfn "========== SQLITE DATABASE =========="

// Connect to SQLite
let sqlConnection =
    new SqliteConnection("Data Source=students.db")

sqlConnection.Open()

printfn "SQLite Connected Successfully"

// Create table
let createTable = sqlConnection.CreateCommand()

createTable.CommandText <-
    "CREATE TABLE IF NOT EXISTS Students
    (Id INTEGER PRIMARY KEY, Name TEXT, Age INTEGER)"

createTable.ExecuteNonQuery() |> ignore

// Display function
let displaySQLite () =

    let command = sqlConnection.CreateCommand()

    command.CommandText <- "SELECT * FROM Students"

    use reader = command.ExecuteReader()

    let mutable found = false

    while reader.Read() do

        found <- true

        printfn "ID: %d, Name: %s, Age: %d"
            (reader.GetInt32(0))
            (reader.GetString(1))
            (reader.GetInt32(2))

    if not found then
        printfn "No student records found."


// CREATE
let insert = sqlConnection.CreateCommand()

insert.CommandText <-
    "INSERT OR REPLACE INTO Students VALUES (1, 'Rahul', 20)"

insert.ExecuteNonQuery() |> ignore

printfn "\nSQLite After Create:"
displaySQLite()


// READ
printfn "\nSQLite After Read:"
displaySQLite()


// UPDATE
let update = sqlConnection.CreateCommand()

update.CommandText <-
    "UPDATE Students SET Name='Aman', Age=21 WHERE Id=1"

update.ExecuteNonQuery() |> ignore

printfn "\nSQLite After Update:"
displaySQLite()


// DELETE
let delete = sqlConnection.CreateCommand()

delete.CommandText <-
    "DELETE FROM Students WHERE Id=1"

delete.ExecuteNonQuery() |> ignore

printfn "\nSQLite After Delete:"
displaySQLite()

sqlConnection.Close()


// ==========================================
// PART 2: MONGODB ATLAS
// ==========================================

printfn "\n========== MONGODB ATLAS =========="

// Enter your Atlas database credentials
let username = "rajaroy51325_db_user"
let password = "loMR094GZOAWG7xH"
// Encode username and password

let encodedUsername =
    Uri.EscapeDataString(username)

let encodedPassword =
    Uri.EscapeDataString(password)






// Connect to MongoDB Atlas
let connectionString =
    sprintf
        "mongodb+srv://%s:%s@cluster0.2xjvmr7.mongodb.net/?retryWrites=true&w=majority"
        encodedUsername
        encodedPassword

let client = new MongoClient(connectionString)

let database = client.GetDatabase("CollegeDB")

let collection =
    database.GetCollection<Student>("Students")

client.GetDatabase("admin")
    .RunCommand<MongoDB.Bson.BsonDocument>(
        MongoDB.Bson.BsonDocument("ping", 1)
    )
    |> ignore

printfn "MongoDB Atlas Connected Successfully"


// Filter
let filter =
    Builders<Student>.Filter.Eq("StudentId", 1)

// Remove previous test record
collection.DeleteOne(filter) |> ignore


// Display function
let displayMongoDB () =

    let students =
        collection.Find(
            Builders<Student>.Filter.Empty
        ).ToList()

    if students.Count = 0 then
        printfn "No student records found."

    for student in students do

        printfn "ID: %d, Name: %s, Age: %d"
            student.StudentId
            student.Name
            student.Age


// CREATE
let student = Student()

student.StudentId <- 1
student.Name <- "Rahul"
student.Age <- 20

collection.InsertOne(student)

printfn "\nMongoDB After Create:"
displayMongoDB()


// READ
printfn "\nMongoDB After Read:"
displayMongoDB()


// UPDATE
let mongoUpdate =
    Builders<Student>.Update
        .Set("Name", "Aman")
        .Set("Age", 21)

collection.UpdateOne(filter, mongoUpdate) |> ignore

printfn "\nMongoDB After Update:"
displayMongoDB()


// DELETE
collection.DeleteOne(filter) |> ignore

printfn "\nMongoDB After Delete:"
displayMongoDB()


// Close message
printfn "\nAll CRUD Operations Completed!"


let result = loadDataAsync() |> Async.RunSynchronously
    printfn "%s" result
