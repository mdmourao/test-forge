/**
 * A buggy calculator implementation - subtract and divide are wrong.
 */
public class Calculator {

    public int add(int a, int b) {
        return a + b;
    }

    public int subtract(int a, int b) {
        // Bug: swapped operands
        return b - a;
    }

    public int multiply(int a, int b) {
        return a * b;
    }

    public int divide(int a, int b) {
        // Bug: no zero check
        return a / b;
    }
}
