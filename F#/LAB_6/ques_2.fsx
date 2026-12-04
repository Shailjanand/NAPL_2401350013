
let rec isPrime n divisor =
    if n < 2 then false
    elif divisor * divisor > n then true
    elif n % divisor = 0 then false
    else isPrime n (divisor + 1)

printf "Enter a number: "
let n = int (System.Console.ReadLine())

if isPrime n 2 then
    printfn "%d is a prime number" n
else
    printfn "%d is not a prime number" n






(ns core
  (:require [ring.adapter.jetty :refer [run-jetty]]
            [clojure.edn :as edn])
  (:import [java.sql DriverManager]))

(def data [10 20 30 40 50])

;; Map, Filter and Reduce
(defn process-data []
  (let [a (map #(* % 2) data)
        b (filter #(> % 50) a)]
    {:result b :total (reduce + b)}))

  ;; Database
(defn db []
  (DriverManager/getConnection "jdbc:sqlite:test.db"))

(defn setup []
  (with-open [c (db) s (.createStatement c)]
    (.execute s "CREATE TABLE IF NOT EXISTS students (id INT, name TEXT)")))

;; Insert data
(defn insert-data [id name]
  (try
    (with-open [c (db)
                s (.prepareStatement c "INSERT INTO students VALUES (?,?)")]
      (.setInt s 1 id)
      (.setString s 2 name)
      (.executeUpdate s))
    "Data inserted"
    (catch Exception e (.getMessage e))))

;; Read data
(defn read-data []
  (try
    (with-open [c (db) s (.createStatement c)
                r (.executeQuery s "SELECT * FROM students")]
      (loop [result []]
        (if (.next r)
          (recur (conj result
            {:id (.getInt r 1) :name (.getString r 2)}))
          result)))
    (catch Exception e (.getMessage e))))

;; Ring HTTP endpoint
(defn app [req]
  (try
    (cond
      (= "/" (:uri req))
      {:status 200 :body (pr-str (process-data))}

      (= "/students" (:uri req))
      {:status 200 :body (pr-str (read-data))}

      (= "/add" (:uri req))
      (let [d (edn/read-string (slurp (:body req)))]
        {:status 200 :body (insert-data (:id d) (:name d))})

      :else {:status 404 :body "Not Found"})
    (catch Exception e
      {:status 500 :body (.getMessage e)})))

(defn -main []
  (setup)
  (run-jetty app {:port 3000 :join? true}))
