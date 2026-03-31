#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import csv
import os
import sys
from dotenv import load_dotenv
import pymysql

def main():
    if len(sys.argv) < 2:
        print("Usage: python3 import_pain_points.py <csv_file_path>")
        sys.exit(1)

    csv_file = sys.argv[1]

    if not os.path.exists(csv_file):
        print(f"Error: File '{csv_file}' not found")
        sys.exit(1)

    load_dotenv()

    conn = pymysql.connect(
        host=os.getenv('DB_HOST'),
        port=int(os.getenv('DB_PORT')),
        user=os.getenv('DB_USER'),
        password=os.getenv('DB_PASSWORD'),
        database=os.getenv('DB_NAME'),
        charset='utf8mb4'
    )

    cursor = conn.cursor()

    cursor.execute("TRUNCATE TABLE zx_pain_points")

    with open(csv_file, 'r', encoding='utf-8') as f:
        reader = csv.reader(f)
        next(reader)

        sql = """
        INSERT INTO zx_pain_points (
            serial_number, name, description,
            tag1, tag1_weight, tag2, tag2_weight, tag3, tag3_weight,
            tag4, tag4_weight, tag5, tag5_weight, tag6, tag6_weight,
            solution, opportunity1, opportunity2, opportunity3,
            sku1, sku2, sku3, sku4,
            core_conflict, potential_risk, expected_effect
        ) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
        """

        count = 0
        for row in reader:
            if len(row) < 26:
                continue

            values = (
                row[0], row[1], row[2],
                row[3], row[4], row[5], row[6], row[7], row[8],
                row[9], row[10], row[11], row[12], row[13], row[14],
                row[15], row[16], row[17], row[18],
                row[19], row[20], row[21], row[22],
                row[23], row[24], row[26] if len(row) > 26 else ''
            )

            cursor.execute(sql, values)
            count += 1

    conn.commit()
    cursor.close()
    conn.close()

    print(f"Successfully imported {count} records")

if __name__ == '__main__':
    main()
