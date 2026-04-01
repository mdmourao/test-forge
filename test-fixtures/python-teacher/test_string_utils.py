"""
Teacher-provided tests for the StringUtils assignment.
Students must implement a StringUtils class with reverse, is_palindrome, and count_vowels methods.
"""
from string_utils import StringUtils


class TestStringUtils:
    def setup_method(self):
        self.utils = StringUtils()

    def test_reverse_simple(self):
        assert self.utils.reverse("hello") == "olleh"

    def test_reverse_empty(self):
        assert self.utils.reverse("") == ""

    def test_reverse_single_char(self):
        assert self.utils.reverse("a") == "a"

    def test_reverse_palindrome(self):
        assert self.utils.reverse("racecar") == "racecar"

    def test_is_palindrome_true(self):
        assert self.utils.is_palindrome("racecar") is True

    def test_is_palindrome_false(self):
        assert self.utils.is_palindrome("hello") is False

    def test_is_palindrome_empty(self):
        assert self.utils.is_palindrome("") is True

    def test_is_palindrome_single(self):
        assert self.utils.is_palindrome("x") is True

    def test_count_vowels_basic(self):
        assert self.utils.count_vowels("hello") == 2

    def test_count_vowels_all_vowels(self):
        assert self.utils.count_vowels("aeiou") == 5

    def test_count_vowels_no_vowels(self):
        assert self.utils.count_vowels("xyz") == 0

    def test_count_vowels_uppercase(self):
        assert self.utils.count_vowels("HELLO") == 2
