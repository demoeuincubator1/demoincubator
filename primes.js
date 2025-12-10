/**
 * Prime Number Generator
 * Generates the first N prime numbers using a trial division algorithm
 */

/**
 * Checks if a given number is prime
 * @param {number} num - The number to check
 * @returns {boolean} - True if prime, false otherwise
 */
function isPrime(num) {
  // Numbers less than 2 are not prime
  if (num < 2) {
    return false;
  }

  // 2 is the only even prime
  if (num === 2) {
    return true;
  }

  // Even numbers greater than 2 are not prime
  if (num % 2 === 0) {
    return false;
  }

  // Check odd divisors up to square root of num
  // Only need to check up to sqrt because if num = a * b,
  // one of the factors must be <= sqrt(num)
  const sqrtNum = Math.sqrt(num);
  for (let i = 3; i <= sqrtNum; i += 2) {
    if (num % i === 0) {
      return false;
    }
  }

  return true;
}

/**
 * Generates the first N prime numbers
 * @param {number} count - How many prime numbers to generate
 * @returns {number[]} - Array of prime numbers
 */
function generatePrimes(count) {
  // Handle edge cases
  if (count <= 0) {
    return [];
  }

  // Floor the count to handle non-integers
  count = Math.floor(count);

  const primes = [];
  let candidate = 2; // Start with the first prime

  // Keep finding primes until we have the requested count
  while (primes.length < count) {
    if (isPrime(candidate)) {
      primes.push(candidate);
    }
    candidate++;
  }

  return primes;
}

// Export for testing (CommonJS for Node.js/Jest)
module.exports = {
  isPrime,
  generatePrimes
};
