### Classes and Objects
- A class is a blueprint for objects that defines what the object will contains that is its data and what will it be able to do that is its behavior
-  A class in itself is not an object but it is a blueprint that is used to create many objects
![[Pasted image 20260207021238.png]]
```cpp
  class Car {

	string brand;
	string model;
	int speed;
	
	public:
	Car(string brand, string model) {
		this->brand = brand;
		this->model = model;
	}
	
	void accelerate(int incr) {
		this->speed += incr;
	}
	
	void displayStatus() {
		cout << "Brand Name: " << this->brand << endl;
		cout << "Model Name: " << this->model << endl;
		cout << "Current Speed: " << this->speed << endl;
	}
};
```
- An Object is an instance of a class
- When you create an object you are necessarily saying 
  *“Take this blueprint (class) and build one actual thing (object) out of it.”*
### Enums
- An enumeration or enum is a special data type that defines fixed set of named constants
- Unlike strings or integers, enums are **type-safe**, meaning the compiler ensures you can only use values that actually exist in your defined set.
- Basically a variable can take only one out of the defined set
![[Pasted image 20260207023212.png]]
- Enums improve readability. The compiler validates enum usages, catching typos and invalid usage earlier. Reduces bugs
- Enums can have their own variables and methods
```java
public enum Coin {
    PENNY(1),
    NICKEL(5),
    DIME(10),
    QUARTER(25);

    private final int value;

    Coin(int value) {
        this.value = value;
    }

    public int getValue() {
        return value;
    }
}
```
### Interface
- An interface is like a contract of methods that every class using that interface must implement. The implementation depends on the class
![[Pasted image 20260207030834.png]]
- An interface only declares _what_ operations are expected. It doesn’t define _how_ they are carried out.
- Different classes can implement the same interface in different ways.This allows your code to work with multiple implementations **interchangeably**.
```java
public class StripePayment implements PaymentGateway {
    public void initiatePayment(double amount) {
        System.out.println("Processing payment via Stripe: $" + amount);
    }
}

public class RazorpayPayment implements PaymentGateway {
    public void initiatePayment(double amount) {
        System.out.println("Processing payment via Razorpay: ₹" + amount);
    }
}
```
- Here PaymentGateway is the interface
```java
  public class CheckoutService {
    private PaymentGateway paymentGateway;

    public CheckoutService(PaymentGateway paymentGateway) {
        this.paymentGateway = paymentGateway;
    }

    public void setPaymentGateway(PaymentGateway paymentGateway) {
        this.paymentGateway = paymentGateway;
    }

    public void checkout(double amount) {
        paymentGateway.initiatePayment(amount);
    }
}
```

```java
public class Main {
    public static void main(String[] args) {
        PaymentGateway stripeGateway = new StripePayment();
        CheckoutService service = new CheckoutService(stripeGateway);
        service.checkout(120.50);  // Output: Processing payment via Stripe: $120.5

       // Switch to Razorpay
        PaymentGateway razorpayGateway = new RazorpayPayment();
        service.setPaymentGateway(razorpayGateway);
        service.checkout(150.50);  // Output: Processing payment via Razorpay: ₹150.5        
    }
}
```
### Encapsulation
- Encapsulation is basically data hiding and controlled access
- Access Modifiers:  Keywords like `private`, `protected`, and `public` are used to control the visibility of attributes and methods.
	- `private`: Accessible only within the same class. This is the primary tool for data hiding.
	- `public`: Accessible from anywhere. This creates the controlled public interface.
- Getters and Setters: These are public methods that provide controlled, indirect access to `private` attributes.
	- **Getter (e.g.,** `**getBalance()**`**):** Provides read-only access to an attribute.
	- **Setter (e.g.,** `**setAmount()**`**):** Allows modifying an attribute, often with validation logic built-in.
```java
class PaymentProcessor {
    private String cardNumber;
    private double amount;

    public PaymentProcessor(String cardNumber, double amount) {
        this.cardNumber = maskCardNumber(cardNumber);
        this.amount = amount;
    }

    private String maskCardNumber(String cardNumber) {
        return "****-****-****-" + cardNumber.substring(cardNumber.length() - 4);
    }

    public void processPayment() {
        System.out.println("Processing payment of " + amount + " for card " + cardNumber);
    }
}

public class Main {
    public static void main(String[] args) {
        PaymentProcessor payment = new PaymentProcessor("1234567812345678", 250.00);
        payment.processPayment();
    }
}
```
### Abstraction
- is basically hiding the internal implementation and only exposing the relevant and high-level functionality
#### Real-World Analogy: Driving a Car
- Think about how you drive a car:
- You turn the **steering wheel**, press the **accelerator**, and shift the **gears**.
- But you **don’t need to know**:
	- How the transmission works
	- How the fuel is injected
	- How torque or combustion is calculated
- All of that mechanical complexity is abstracted away behind a **simple interface** — the steering wheel, pedals, and gear lever.
- That’s exactly what **abstraction** does in software. It lets you use complex systems through simple, high-level interactions.
![[Pasted image 20260207032637.png]]
### Inheritance
- this allows one class (child class) to inherit properties of another class (parent class)
	*Inheritance enables **code reuse** by letting you define common logic once in a base class and then **extend or specialize** it in multiple derived classes.*
- The child class can have its own properties
![[Pasted image 20260207132054.png]]
- When a class inherits from another:
	1. the subclass inherits all its non private fields and methods
	2. the subclass can override inherited methods to provide the different implementation
	3. subclass can also extend the superclass by adding new field and methods
```java
class Car {

	protected String make;
	protected String model;
	
	public void startEngine() {
		System.out.println("Engine started");
	}

	public void stopEngine() {
		System.out.println("Engine stopped");
	}
}

  

class ElectricCar extends Car {
	@Override
	public void startEngine() {
		System.out.println("Electric Car started");
	}
	
	public void display() {
		System.out.println("Make: " + this.make);
	}
}

// this is wroing, as the Car class may not have some properties tha ElectricCar class has and hence this is not allowed.
ElectricCar eCar = new Car();
// this is allowed but it wont have ElectricCar class' properties
Car eCar = new ElectricCar();
// This is also allowed and it would have all the properties of both tha classes
ElectricCar eCar = new Car()

```
##### **Use inheritance when:**
- There is a **clear "is-a" relationship** (e.g., `Dog is an Animal`, `Car is a Vehicle`)
- The parent class defines **common behavior** or data that should be shared
- The child class **does not violate** the behavior expected from the parent
- You want to promote **code reuse** through shared logic and structure
##### **Avoid inheritance when:**
- The relationship is more of a **“has-a”** or **“uses-a”** (e.g., a `Car` has an `Engine`, not is an `Engine`)
- You want to **combine behaviors dynamically**
- You need **flexibility** or **runtime switching** between behaviors
- You don’t want child classes to be tightly coupled to parent internals
### Polymorphism
- allows same method name or interface with different behavior
- Enhances loose coupling and flexibility
- There are two types of polymorphism:
##### Compile time (static binding)
- also known as method overloading. You have multiple methods having the same name, but different return types or different number of parameters or parameters with different data types
```java
public class Calculator {
    public int add(int a, int b) {
        return a + b;
    }

    public double add(double a, double b) {
        return a + b;
    }

    public int add(int a, int b, int c) {
        return a + b + c;
    }
}
```
##### Runtime (dynamic binding)
- Also known as **method overriding**, this happens when:
- A subclass **overrides** a method defined in its superclass or interface.
- The method to invoke is determined **at runtime**, based on the actual object type.
```java
public interface NotificationSender {
    void sendNotification(String message);
}
// overriding it in the subclass
public class EmailSender implements NotificationSender {
    public void sendNotification(String message) {
        System.out.println("Sending EMAIL: " + message);
    }
}

public class SmsSender implements NotificationSender {
    public void sendNotification(String message) {
        System.out.println("Sending SMS: " + message);
    }
}
```
