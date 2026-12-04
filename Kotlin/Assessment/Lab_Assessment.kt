data class Course(
    val id: Int,
    val name: String,
    val studentName: String?,
    val fees: Double?,
    val duration: Int?
)


fun Course.hasStudent(): Boolean {
    return studentName != null
}


fun Course.displayCourse() {
    println("Course: $name, Student: ${studentName ?: "Not Registered"}, Fees: ${fees ?: 0.0}")
}


class CourseBuilder {
    var id: Int = 0
    var name: String = ""
    var studentName: String? = null
    var fees: Double? = null
    var duration: Int? = null

    fun build(): Course {
        return Course(id, name, studentName, fees, duration)
    }
}

fun course(block: CourseBuilder.() -> Unit): Course {
    val builder = CourseBuilder()
    builder.block()
    return builder.build()
}

fun main() {

   
    val c1 = course {
        id = 1
        name = "Kotlin"
        studentName = "Rahul"
        fees = 5000.0
        duration = 3
    }

    val c2 = course {
        id = 2
        name = "Java"
        studentName = "Aman"
        fees = 4000.0
        duration = 2
    }

    val c3 = course {
        id = 3
        name = "Python"
        studentName = null
        fees = 3000.0
        duration = 4
    }

    val c4 = course {
        id = 4
        name = "Web Development"
        studentName = "Priya"
        fees = null
        duration = 5
    }

    val courses = listOf(c1, c2, c3, c4)

    println("----- All Courses -----")
    courses.forEach { it.displayCourse() }

    
    val names = courses.map { it.name }
    println("\nCourse Names: $names")


    val registered = courses.filter { it.hasStudent() }
    println("\nRegistered Courses:")
    registered.forEach { println(it.name) }

  
    val totalFees = courses.mapNotNull { it.fees }
        .reduce { total, fee -> total + fee }
    println("\nTotal Fees: $totalFees")

  
    val grouped = courses.groupBy { it.duration }
    println("\nCourses Grouped By Duration:")
    grouped.forEach { (duration, list) ->
        println("$duration months: ${list.map { it.name }}")
    }

 
    println("\nChecking Course Registration:")
    courses.forEach {
        println("${it.name}: ${it.hasStudent()}")
    }
}




data class Product(val name: String, val price: Double)

fun main() {

    // Creating product list
    val products = listOf(
        Product("Pen", 20.0),
        Product("Book", 150.0),
        Product("Bag", 600.0),
        Product("Bottle", 120.0)
    )

    // (a) Products costing more than 100
    val expensive = products.filter { it.price > 100 }
        .map { it.name }

    println("Products costing more than 100:")
    println(expensive)

    // (b) Sort products by price
    val sorted = products.sortedBy { it.price }

    println("Products sorted by price:")
    sorted.forEach {
        println("${it.name} - ${it.price}")
    }

    // (c) Total price
    val total = products.sumOf { it.price }

    println("Total Price = $total")

    // Most expensive product
    val maxProduct = products.maxByOrNull { it.price }

    println("Most Expensive Product = ${maxProduct?.name}")
}
