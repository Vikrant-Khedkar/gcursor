def greet(name):
    """A simple greeting function"""
    return f"Hello, {name}!"

class Greeter:
    """A class that provides greeting functionality"""
    
    def __init__(self, name):
        self.name = name
    
    def greet(self):
        """Return a greeting message"""
        return f"Hello from Greeter, {self.name}!"

# Main execution
if __name__ == "__main__":
    print(greet("World"))
    g = Greeter("User")
    print(g.greet())
