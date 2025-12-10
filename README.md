# Simple Calculator

A clean, modern calculator web application built with vanilla JavaScript. Designed to be easily expandable with new features and operations.

## Features

- **Basic Operations**: Addition, subtraction, multiplication, division
- **Percentage Calculation**: Convert numbers to percentages
- **Keyboard Support**: Full keyboard input support
- **Delete Function**: Remove last digit
- **Clear Function**: Reset calculator
- **Responsive Design**: Works on desktop and mobile
- **Clean UI**: Modern, gradient design

## Getting Started

Simply open `index.html` in your web browser. No installation or build process required!

## How to Use

### Mouse/Touch:
- Click number buttons to enter numbers
- Click operator buttons (+, −, ×, ÷) to select operation
- Click = to calculate result
- Click C to clear
- Click DEL to delete last digit
- Click % to convert to percentage

### Keyboard:
- `0-9` and `.` for numbers
- `+`, `-`, `*`, `/` for operations
- `Enter` or `=` to calculate
- `Escape` to clear
- `Backspace` to delete
- `%` for percentage

## Project Structure

```
demoincubator/
├── index.html       # HTML structure
├── styles.css       # Styling
├── calculator.js    # Calculator logic
└── README.md        # This file
```

## Demo Tasks for Claude Code

This project is designed to help you explore Claude Code's capabilities. Try these tasks:

### Beginner Tasks

1. **Add a square root button**
   - Task: "Add a square root (√) button and functionality"
   - Files to modify: `index.html`, `calculator.js`

2. **Add calculation history**
   - Task: "Display the last 5 calculations below the calculator"
   - Files to modify: `index.html`, `styles.css`, `calculator.js`

3. **Change color theme**
   - Task: "Change the calculator to a dark theme with green accents"
   - File to modify: `styles.css`

4. **Add button click animation**
   - Task: "Add a ripple effect when buttons are clicked"
   - Files to modify: `styles.css`, `calculator.js`

### Intermediate Tasks

5. **Add scientific calculator mode**
   - Task: "Add a toggle to switch between basic and scientific mode with sin, cos, tan functions"
   - Files to modify: All files

6. **Add memory functions**
   - Task: "Implement M+, M-, MR, MC (memory add, subtract, recall, clear) buttons"
   - Files to modify: `index.html`, `calculator.js`

7. **Fix division by zero**
   - Task: "Handle division by zero gracefully with an error message"
   - File to investigate: `calculator.js:60-74`

8. **Add expression preview**
   - Task: "Show the full expression being built (e.g., '5 + 3 × 2') before calculating"
   - Files to modify: `calculator.js`, `styles.css`

### Advanced Tasks

9. **Add unit converter**
   - Task: "Add a tab/mode for unit conversion (length, weight, temperature)"
   - Files to modify: All files

10. **Implement calculation history with localStorage**
    - Task: "Save calculation history to localStorage and display it in a sidebar"
    - Files to modify: `index.html`, `styles.css`, `calculator.js`

11. **Add graphing capability**
    - Task: "Add a simple function grapher for equations like y = 2x + 3"
    - Files to modify: All files, may need canvas

12. **Refactor to modules**
    - Task: "Refactor calculator.js into ES6 modules (Calculator class, UI handler, event handler)"
    - File to refactor: `calculator.js`

13. **Add multiple themes**
    - Task: "Implement a theme switcher with 3-5 different color schemes"
    - Files to modify: `index.html`, `styles.css`, `calculator.js`

## Known Enhancement Opportunities

- No calculation history tracking
- Division by zero not handled
- No scientific functions
- No memory functions
- No undo/redo capability
- Single theme only
- No parentheses support for complex expressions

## Code Architecture

The calculator uses a clean class-based architecture:

- **Calculator Class**: Manages state and computation logic
- **Event Listeners**: Handle user input (clicks and keyboard)
- **Display Update**: Renders current state to DOM

This makes it easy to extend with new features!

## Technologies Used

- HTML5
- CSS3 (Grid, Flexbox, Gradients)
- Vanilla JavaScript (ES6 Classes)

## Prime Number Generator

This project includes a prime number generator utility (`primes.js`) developed using Test-Driven Development (TDD).

### Usage

```javascript
const { generatePrimes, isPrime } = require('./primes');

// Generate first 10 prime numbers
const primes = generatePrimes(10);
console.log(primes); // [2, 3, 5, 7, 11, 13, 17, 19, 23, 29]

// Check if a number is prime
console.log(isPrime(17)); // true
console.log(isPrime(18)); // false
```

### Running Tests

```bash
npm test                # Run all tests
npm run test:watch      # Run tests in watch mode
npm run test:coverage   # Run tests with coverage report
```

### API Reference

#### `generatePrimes(count)`
Generates the first N prime numbers.

- **Parameters**: `count` (number): How many prime numbers to generate
- **Returns**: Array of prime numbers
- **Examples**:
  - `generatePrimes(10)` → `[2, 3, 5, 7, 11, 13, 17, 19, 23, 29]`
  - `generatePrimes(0)` → `[]`

#### `isPrime(num)`
Checks if a given number is prime.

- **Parameters**: `num` (number): The number to check
- **Returns**: Boolean (true if prime, false otherwise)
- **Examples**:
  - `isPrime(7)` → `true`
  - `isPrime(8)` → `false`

## License

Free to use for learning and demonstration purposes.
