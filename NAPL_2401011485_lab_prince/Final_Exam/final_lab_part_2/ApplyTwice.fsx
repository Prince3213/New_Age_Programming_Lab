let applyTwice f x = f (f x)

let resultA = applyTwice (fun x -> x * 3) 5
printfn "(a) applyTwice result: %d" resultA

let add x y = x + y
let addTen = add 10

let resultB = [1; 2; 3] |> List.map addTen
printfn "(b) Partial application result: %A" resultB

let resultC =
    [1 .. 6]
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)
    |> List.sum

printfn "(c) Pipeline result: %d" resultC
