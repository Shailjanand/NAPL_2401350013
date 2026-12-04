
(ns lab-assessment.core
  (:import [java.sql DriverManager]))


(def data [10 20 30 40 50])


(defn process-data []
  (let [a (map #(* % 2) data)
        b (filter #(> % 50) a)]
    (println "Result:" b)
    (println "Total:" (reduce + b))))
(defn database []
  (try
    (with-open [c (DriverManager/getConnection "jdbc:sqlite:test.db")
                s (.createStatement c)]
      (.execute s "CREATE TABLE IF NOT EXISTS student (id INT, name TEXT)")
      (.execute s "INSERT INTO student VALUES (1,'Aman')")
      (println "Database connected"))
    (catch Exception e
      (println "Error:" (.getMessage e)))))


(defn -main []
  (process-data)
  (database))