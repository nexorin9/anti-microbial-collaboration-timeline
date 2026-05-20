"""
配置加载模块
从 threshold_config.json 加载阈值配置
"""

import json
import os
from typing import Optional


class ConfigLoader:
    """配置加载器"""

    def __init__(self, config_path: Optional[str] = None):
        """
        初始化配置加载器

        Args:
            config_path: 配置文件路径，默认使用 engine/threshold_config.json
        """
        if config_path is None:
            # 默认路径
            base_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
            config_path = os.path.join(base_dir, "engine", "threshold_config.json")

        self.config_path = config_path
        self._config = None

    def load(self) -> dict:
        """
        加载配置文件

        Returns:
            配置字典
        """
        if not os.path.exists(self.config_path):
            raise FileNotFoundError(f"配置文件未找到: {self.config_path}")

        with open(self.config_path, "r", encoding="utf-8") as f:
            self._config = json.load(f)

        return self._config

    def get_threshold_minutes(self) -> int:
        """
        获取超时阈值（分钟）

        Returns:
            超时阈值，默认 30
        """
        if self._config is None:
            self.load()

        return self._config.get("threshold_minutes", 30)

    def get(self, key: str, default=None):
        """获取配置项"""
        if self._config is None:
            self.load()

        return self._config.get(key, default)


def load_config(config_path: Optional[str] = None) -> dict:
    """
    便捷函数：加载配置文件

    Args:
        config_path: 配置文件路径

    Returns:
        配置字典
    """
    loader = ConfigLoader(config_path)
    return loader.load()


def get_threshold(config_path: Optional[str] = None) -> int:
    """
    便捷函数：获取超时阈值

    Args:
        config_path: 配置文件路径

    Returns:
        超时阈值（分钟）
    """
    loader = ConfigLoader(config_path)
    return loader.get_threshold_minutes()