class StringUtils:
    def reverse(self, s: str) -> str:
        # Bug: returns the string as-is instead of reversing
        return s

    def is_palindrome(self, s: str) -> bool:
        # Bug: always returns True
        return True

    def count_vowels(self, s: str) -> int:
        # This one works correctly
        return sum(1 for c in s.lower() if c in "aeiou")
