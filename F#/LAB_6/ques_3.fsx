
open System
open System.Text.RegularExpressions

// Task 1: Reverse string and check palindrome
let reverseString (s: string) =
    String(Array.rev (s.ToCharArray()))

let isPalindrome (s: string) =
    s = reverseString s

printfn "TASK 1: Reverse and Palindrome"

let strings1 = ["madam"; "hello"; "level"]

List.iter (fun s ->
    printfn "Original: %s" s
    printfn "Reversed: %s" (reverseString s)
    printfn "Palindrome: %b\n" (isPalindrome s)
) strings1


// Task 2: Transform strings using pattern matching
let transformString (s: string) =
    match s with
    | x when x.Length > 0 && x |> Seq.forall Char.IsLetter ->
        x.ToUpper()
    | x when x.Length > 0 && x |> Seq.forall Char.IsDigit ->
        x + x
    | _ -> s

printfn "TASK 2: String Transformation"

let strings2 = ["hello"; "123"; "abc123"]

List.iter (fun s ->
    printfn "%s -> %s" s (transformString s)
) strings2


// Task 3: Email validation using Regex
let isValidEmail (email: string) =
    Regex.IsMatch(
        email,
        @"^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$"
    )

printfn "\nTASK 3: Email Validation"

let emails = [
    "user@example.com"
    "invalid-email"
    "student123@gmail.com"
]

List.iter (fun email ->
    printfn "%s -> Valid: %b" email (isValidEmail email)
) emails




(ns core
  (:import [java.sql DriverManager]))

;; Dataset
(def data [10 20 30 40 50])

;; Map, Filter and Reduce
(defn process-data []
  (let [a (map #(* % 2) data)
        b (filter #(> % 50) a)]
    (println "Result:" b)
    (println "Total:" (reduce + b))))

;; Database
(defn database []
  (try
    (with-open [c (DriverManager/getConnection "jdbc:sqlite:test.db")
                s (.createStatement c)]
      (.execute s "CREATE TABLE IF NOT EXISTS student (id INT, name TEXT)")
      (.execute s "INSERT INTO student VALUES (1,'Aman')")
      (println "Database connected"))
    (catch Exception e
      (println "Error:" (.getMessage e)))))

;; Main
(defn -main []
  (process-data)
  (database))

