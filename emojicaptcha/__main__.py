#!/usr/bin/env python
# -*- coding: utf-8 -*-

import os
import random
from functools import lru_cache
from io import BytesIO

from PIL import Image

from emojicaptcha.emojis import supported_emojis, emojis_files
from emojicaptcha.types import Captcha

DATA_DIR = os.path.join(os.path.abspath(os.path.dirname(__file__)))
DEFAULT_BACKGROUND_PATH = os.path.join(DATA_DIR, "img/background.png")


@lru_cache(maxsize=128)
def _load_image(image_path: str) -> Image.Image:
    """
    Cached image loader to avoid repeated disk I/O operations.

    Args:
        image_path: Path to the image file.

    Returns:
        PIL Image object.
    """
    return Image.open(image_path)


class EmojiCaptcha:
    def __init__(self, background: str | None = None) -> None:
        """
        Initializes EmojiCaptcha.

        Args:
            background: Optional path to a background image for the captcha.
                        If None, uses DEFAULT_BACKGROUND_PATH.
        """
        self.background_path = background if background else DEFAULT_BACKGROUND_PATH
        # Cache the background image for better performance when generating multiple captchas
        self._background_image = _load_image(self.background_path)

    @staticmethod
    def _generate_captcha_image(background_path: str, variants_count: int, data_dir: str) -> Captcha:
        """
        Generates the captcha image.
        """
        # Load background using cached loader and copy to avoid mutating cached image
        background = _load_image(background_path).copy()
        image_obj = BytesIO()

        # Ensure variants_count is not None for range, default to 6 if None
        num_variants = variants_count if variants_count is not None else 6
        # Clamp variants_count to avoid exceeding available emojis
        num_variants = min(num_variants, len(supported_emojis))

        # Generate a list of random unique emoji characters (unicode)
        # Using random.sample() ensures no duplicates in options
        selected_emojis = random.sample(supported_emojis, num_variants)

        # Choose one of the selected emojis as the correct answer
        answer_emoji_char = random.choice(selected_emojis)
        # Get the file path for the answer emoji image
        answer_emoji_image_path = os.path.join(data_dir, emojis_files[answer_emoji_char])
        # Load the answer emoji image using cached loader
        emoji_img = _load_image(answer_emoji_image_path)

        background.paste(
            im=emoji_img,  # Image to paste
            mask=emoji_img,  # Use alpha channel of emoji_img as mask for transparency
            box=(  # Center the emoji in the background
                background.size[0] // 2 - emoji_img.size[0] // 2,
                background.size[1] // 2 - emoji_img.size[1] // 2,
            ),
        )
        # PNG is lossless, quality parameter is unnecessary (only applies to JPEG)
        background.save(image_obj, "PNG")

        # Reset stream position for immediate reading without requiring user to seek(0)
        image_obj.seek(0)

        return Captcha(image=image_obj, solution=answer_emoji_char, options=selected_emojis)

    def generate(self, variants_count: int | None = 6) -> Captcha:
        """
        Main function to Generate Captcha
        """
        return EmojiCaptcha._generate_captcha_image(
            background_path=self.background_path,
            variants_count=variants_count,
            data_dir=DATA_DIR  # Use the module-level DATA_DIR
        )

    @staticmethod
    def get_captcha(background_path: str | None = None, variants_count: int = 6) -> Captcha:
        """
        Generates a captcha without needing an instance of EmojiCaptcha.

        Args:
            background_path: Optional path to a background image. Uses default if None.
            variants_count: Number of emoji options to present. Defaults to 6.

        Returns:
            A Captcha object.
        """
        actual_background_path = (
            background_path if background_path else DEFAULT_BACKGROUND_PATH
        )
        return EmojiCaptcha._generate_captcha_image( # Use cls for classmethod call
            background_path=actual_background_path,
            variants_count=variants_count,
            data_dir=DATA_DIR, # DATA_DIR is module level
        )


if __name__ == "__main__":
    # Get captcha using the new class method
    captcha_data = EmojiCaptcha.get_captcha()

    # Print some information
    # Note: The Captcha named tuple uses 'solution' for the answer and 'options' for the emoji list.
    print(f"Captcha solution: {captcha_data.solution}")
    print(f"Captcha options: {captcha_data.options}")

    # Save the image to a file
    # No need to seek(0) anymore - the image stream is already at the beginning
    with open("example_captcha.png", "wb") as f:
        f.write(captcha_data.image.read())
    print("Example captcha image saved to example_captcha.png")

    # Optional: demonstrate with a custom background (using the default as an example)
    # This demonstrates passing the background argument, though it uses the same default.
    # For a true custom background, replace DEFAULT_BACKGROUND_PATH with an actual path to a different image.
    custom_bg_captcha_data = EmojiCaptcha.get_captcha(background_path=DEFAULT_BACKGROUND_PATH, variants_count=8)
    print(f"Custom BG Captcha solution: {custom_bg_captcha_data.solution}")
    print(f"Custom BG Captcha options: {custom_bg_captcha_data.options}")
    with open("custom_example_captcha.png", "wb") as f:
        f.write(custom_bg_captcha_data.image.read())
    print("Custom background example captcha image saved to custom_example_captcha.png")
