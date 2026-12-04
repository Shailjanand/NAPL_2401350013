
open System


let list1 = [1; 2; 3; 4; 5]
let list2 = [10; 15; 20; 25; 30]


printfn "----- List.map -----"

let square1 = List.map (fun x -> x * x) list1
let square2 = List.map (fun x -> x * x) list2

printfn "List 1 squares: %A" square1
printfn "List 2 squares: %A" square2


printfn "\n----- List.filter -----"

let even1 = List.filter (fun x -> x % 2 = 0) list1
let even2 = List.filter (fun x -> x % 2 = 0) list2

printfn "List 1 even numbers: %A" even1
printfn "List 2 even numbers: %A" even2


printfn "\n----- List.fold -----"

let sum1 = List.fold (fun acc x -> acc + x) 0 list1
let sum2 = List.fold (fun acc x -> acc + x) 0 list2

printfn "List 1 sum: %d" sum1
printfn "List 2 sum: %d" sum2

printfn "\nAll operations completed successfully!"
