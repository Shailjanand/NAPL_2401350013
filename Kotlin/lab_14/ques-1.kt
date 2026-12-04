
fun main() {

    // 1. LIST
    println("----- LIST -----")

    val readList = listOf(10, 20, 30, 40)
    println("Read Only List: $readList")
    println("Contains 20: ${readList.contains(20)}")
    println("Get element: ${readList[1]}")

    val mutableList = mutableListOf(10, 20, 30)
    mutableList.add(40)
    mutableList.remove(20)
    println("Mutable List: $mutableList")


    // 2. SET
    println("\n----- SET -----")

    val readSet = setOf(1, 2, 3, 4)
    println("Read Only Set: $readSet")
    println("Contains 2: ${readSet.contains(2)}")

    val mutableSet = mutableSetOf(1, 2, 3)
    mutableSet.add(4)
    mutableSet.remove(2)
    println("Mutable Set: $mutableSet")


    // 3. MAP
    println("\n----- MAP -----")

    val readMap = mapOf(1 to "A", 2 to "B")
    println("Read Only Map: $readMap")
    println("Get value: ${readMap[1]}")
    println("Contains key 2: ${readMap.containsKey(2)}")

    val mutableMap = mutableMapOf(1 to "Apple", 2 to "Banana")
    mutableMap[3] = "Mango"
    mutableMap.remove(2)
    println("Mutable Map: $mutableMap")


    // 4. FUNCTIONAL TRANSFORMATIONS
    println("\n----- TRANSFORMATIONS -----")

    val numbers = listOf(1, 2, 3, 4, 5)

    val doubled = numbers.map { it * 2 }
    println("Map: $doubled")

    val even = numbers.filter { it % 2 == 0 }
    println("Filter: $even")

    val sum = numbers.reduce { a, b -> a + b }
    println("Reduce (Sum): $sum")


    // 5. SORTING AND GROUPING STUDENTS
    println("\n----- STUDENTS -----")

    data class Student(val name: String, val percentage: Int)

    val students = listOf(
        Student("shailja", 85),
        Student("tarun", 70),
        Student("anish", 95),
        Student("aryan", 80)
    )

    val sortedStudents = students.sortedByDescending { it.percentage }

    println("Sorted Students:")
    sortedStudents.forEach {
        println("${it.name} - ${it.percentage}%")
    }

    val groupedStudents = students.groupBy {
        if (it.percentage >= 80) "Above 80"
        else "Below 80"
    }

    println("\nGrouped Students:")
    println(groupedStudents)
}





data class Course(
    val id: Int,
    val name: String,
    val studentName: String?,
    val fees: Double?,
    val duration: Int?
)

// Extension Function 1: Check if course has student
fun Course.hasStudent(): Boolean {
    return studentName != null
}

// Extension Function 2: Display course details
fun Course.displayCourse() {
    println("Course: $name, Student: ${studentName ?: "Not Registered"}, Fees: ${fees ?: 0.0}")
}

// DSL for course configuration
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

    // Creating courses using DSL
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

    // 1. MAP: Get all course names
    val names = courses.map { it.name }
    println("\nCourse Names: $names")

    // 2. FILTER: Get registered courses
    val registered = courses.filter { it.hasStudent() }
    println("\nRegistered Courses:")
    registered.forEach { println(it.name) }

    // 3. REDUCE: Calculate total fees
    val totalFees = courses.mapNotNull { it.fees }
        .reduce { total, fee -> total + fee }
    println("\nTotal Fees: $totalFees")

    // 4. GROUP BY: Group courses by duration
    val grouped = courses.groupBy { it.duration }
    println("\nCourses Grouped By Duration:")
    grouped.forEach { (duration, list) ->
        println("$duration months: ${list.map { it.name }}")
    }

    // Using extension function
    println("\nChecking Course Registration:")
    courses.forEach {
        println("${it.name}: ${it.hasStudent()}")
    }
}
