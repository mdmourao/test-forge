import org.junit.Test;
import static org.junit.Assert.*;

/**
 * Teacher-provided tests for the Calculator assignment.
 * Students must implement a Calculator class with add, subtract, multiply, divide methods.
 */
public class CalculatorTest {

    @Test
    public void testAddPositiveNumbers() {
        Calculator calc = new Calculator();
        assertEquals(5, calc.add(2, 3));
    }

    @Test
    public void testAddNegativeNumbers() {
        Calculator calc = new Calculator();
        assertEquals(-5, calc.add(-2, -3));
    }

    @Test
    public void testAddZero() {
        Calculator calc = new Calculator();
        assertEquals(7, calc.add(7, 0));
    }

    @Test
    public void testSubtract() {
        Calculator calc = new Calculator();
        assertEquals(1, calc.subtract(3, 2));
    }

    @Test
    public void testSubtractNegativeResult() {
        Calculator calc = new Calculator();
        assertEquals(-1, calc.subtract(2, 3));
    }

    @Test
    public void testMultiply() {
        Calculator calc = new Calculator();
        assertEquals(6, calc.multiply(2, 3));
    }

    @Test
    public void testMultiplyByZero() {
        Calculator calc = new Calculator();
        assertEquals(0, calc.multiply(5, 0));
    }

    @Test
    public void testDivide() {
        Calculator calc = new Calculator();
        assertEquals(2, calc.divide(6, 3));
    }

    @Test(expected = ArithmeticException.class)
    public void testDivideByZero() {
        Calculator calc = new Calculator();
        calc.divide(1, 0);
    }
}
