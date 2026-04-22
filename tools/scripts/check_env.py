#!/usr/bin/env python3

from __future__ import annotations

import os
import socket
import sys
from typing import Iterable


def parse_host_port(value: str, default_port: int) -> tuple[str, int]:
    if not value:
        return ("127.0.0.1", default_port)
    if ":" not in value:
        return (value, default_port)
    host, port = value.rsplit(":", 1)
    return (host or "127.0.0.1", int(port))


def check_port(name: str, host: str, port: int) -> str:
    try:
        with socket.create_connection((host, port), timeout=2):
            return f"[OK] {name}: {host}:{port}"
    except OSError as exc:
        return f"[FAIL] {name}: {host}:{port} -> {exc}"


def print_items(title: str, items: Iterable[str]) -> None:
    print(title)
    for item in items:
        print(f"  - {item}")


def main() -> int:
    api_base = os.getenv("NEXT_PUBLIC_API_BASE_URL", "http://localhost:8080")
    mysql_dsn = os.getenv(
        "MYSQL_DSN",
        "vikings:vikings@tcp(127.0.0.1:3307)/vikings?parseTime=true",
    )
    redis_addr = os.getenv("REDIS_ADDR", "127.0.0.1:6380")

    env_items = [
        f"NEXT_PUBLIC_API_BASE_URL={api_base}",
        f"MYSQL_DSN={mysql_dsn}",
        f"REDIS_ADDR={redis_addr}",
    ]
    print_items("Environment", env_items)

    checks: list[str] = []
    mysql_target = mysql_dsn.split("@tcp(", 1)[1].split(")", 1)[0] if "@tcp(" in mysql_dsn else "127.0.0.1:3306"
    mysql_host, mysql_port = parse_host_port(mysql_target, 3307)
    redis_host, redis_port = parse_host_port(redis_addr, 6380)
    checks.append(check_port("MySQL", mysql_host, mysql_port))
    checks.append(check_port("Redis", redis_host, redis_port))
    print_items("Reachability", checks)

    return 0 if all(item.startswith("[OK]") for item in checks) else 1


if __name__ == "__main__":
    sys.exit(main())
