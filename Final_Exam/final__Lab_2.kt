data class product(val name: String, val price: Double)
    fun main(){
          val products = listOf( Product("Pen", 20.0), Product("Book", 150.0), Product("Bag", 600.0), Product("Bottle", 120.0))

           val Expensive = products.filter { it.price > 100 }.map{it.name}

           println("Product costs more than 100")
           println("Expensive")

             val sorted = products.sortedBy { it.price }
              sorted.forEach {
        println("${it.name} - ${it.price}")
    }
    val total = products.sumOf { it.price }

    println("Total Price = $total")

   
    val maxProduct = products.maxByOrNull { it.price }

    println("Most Expensive Product = ${maxProduct?.name}")

   
        
    }
