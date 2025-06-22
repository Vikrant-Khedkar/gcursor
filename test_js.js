// A simple greeting function
function greet(name) {
    return `Hello, ${name}!`;
}

// A class that provides greeting functionality
class Greeter {
    constructor(name) {
        this.name = name;
    }

    // Return a greeting message
    greet() {
        return `Hello from Greeter, ${this.name}!`;
    }
}

// Main execution
console.log(greet("World"));
const g = new Greeter("User");
console.log(g.greet());
