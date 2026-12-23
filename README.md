# installer-builder (`ib`)

כלי שורת פקודה שבונה חבילות התקנה ל־Windows (קובצי MSI) מתוך קובץ הגדרות פשוט, `installer.yaml`.
הכלי מייצר קוד מקור בפורמט WiX ומהדר אותו ל־MSI. הבנייה רצה על Linux (באמצעות `wixl`), כך שאפשר לבנות התקנות בתהליך בנייה אוטומטי בלי מכונת Windows.

הכלי נכתב מאפס לפי התיעוד הפומבי של Windows Installer ושל WiX.

## מצב נוכחי

אב טיפוס. התקנה, התקנה שקטה עם פרמטרים, שירות, הסרה, שדרוג גרסה (כולל שמירת ההגדרות) מסכי האשף, שדות קלט והרצת פקודות נבדקו ידנית על Windows עם פרויקט הדוגמה. ההתקנה בעברית נבדקה בהרצה אוטומטית על Windows Server 2025.

## התקנת הדרישות

```bash
apt-get install -y wixl msitools
```

```bash
go build -o ib ./cmd/ib
```

## שימוש

```bash
ib init            # יוצר installer.yaml התחלתי, עם upgradeCode חדש
```

```bash
ib validate        # בודק את קובץ ההגדרות
```

```bash
ib build           # בונה dist/<שם>-<גרסה>-<ארכיטקטורה>.msi
```

```bash
ib generate -o product.wxs   # כותב רק את קוד ה-WiX, בלי לבנות
```

## מה נתמך

| יכולת | בקובץ ההגדרות |
|---|---|
| העתקת קבצים ותיקיות | `files` (קובץ, תיקייה או תבנית כמו `build/*`) |
| קיצורי דרך | `shortcuts` (תפריט התחלה או שולחן עבודה) |
| קיצור דרך לתוכנה של Windows | `shortcuts` עם `target` כמו `[System64Folder]WindowsPowerShell\v1.0\powershell.exe` ו־`arguments` |
| שירותי Windows | `services` (התקנה, הפעלה, עצירה והסרה) |
| ערכי Registry | `registry` |
| פרמטרים להתקנה שקטה | `properties` |
| התקנה לכל המחשב או למשתמש | `install.scope` |
| 64 או 32 ביט | `install.arch` |
| מסכי אשף התקנה | `wizard` (פתיחה, רישיון, בחירת תיקייה, אישור, התקדמות, סיום) |
| שדות קלט באשף | `properties` עם `prompt` (שדה חובה עם `required`, שדה מוסתר עם `secret`) |
| הרצת פקודות בהתקנה ובהסרה | `actions` |
| אשף בעברית, מימין לשמאל | `product.language: he` |
| שדרוג גרסה | אוטומטי: גרסה חדשה מסירה את הישנה, ונחסמת התקנה של גרסה ישנה מעל חדשה |

דוגמה מלאה: `examples/demo/installer.yaml`. לבנייה שלה: `examples/demo/build.sh`.

### התקנה שקטה עם פרמטרים

```bat
msiexec /i Demo-App-1.2.3-x64.msi /qn SERVER_URL=https://server.example.com ENROLL_KEY=abc123
```

כל פרמטר נשמר ב־Registry תחת `Software\<יצרן>\<מוצר>`, והאפליקציה קוראת אותו משם.
בשדרוג הערך השמור נשאר, אלא אם ניתן ערך חדש בשורת הפקודה.
פרמטר שמסומן `secret: true` מוסתר מקובץ הלוג של ההתקנה ו**לא נשמר** ב־Registry.

### אשף ההתקנה

בהתקנה בלחיצה כפולה מוצג אשף. בהתקנה שקטה (`/qn`) הוא לא מוצג.

```yaml
wizard:
  license: license.txt    # אופציונלי: מוסיף מסך רישיון שחובה לאשר (‎.txt או ‎.rtf)
  chooseFolder: true      # מסך בחירת תיקיית התקנה (ברירת מחדל: true)
  # enabled: false        # מבטל את האשף ומשאיר רק חלון התקדמות
```

תיקיית ההתקנה שנבחרה נשמרת, ושדרוג מתקין לאותה תיקייה. אפשר לקבוע אותה גם בהתקנה שקטה:

```bat
msiexec /i Demo-App-1.4.0-x64.msi /qn INSTALLFOLDER="D:\Apps\Demo"
```

### שדות קלט באשף

פרמטר עם `prompt` מקבל שדה במסך "Settings" באשף. הערך מגיע מהאשף או משורת הפקודה, לפי אותו שם.

```yaml
properties:
  - name: SERVER_URL
    default: https://localhost
    prompt: Server address
    required: true          # "הבא" אפור כל עוד השדה ריק
  - name: ENROLL_KEY
    secret: true            # מוסתר בהקלדה, לא נכתב ללוג ולא נשמר ב-Registry
    prompt: Enrollment key
```

### התקנה בעברית

```yaml
product:
  name: האפליקציה שלי
  language: he
```

- כל מסכי האשף מתורגמים, והפריסה והתמונות מתהפכות לימין־לשמאל.
- שם המוצר, קיצורי דרך, שמות קבצים, ערכים ופקודות יכולים להיות בעברית, גם כשהאשף באנגלית.
- שדות להקלדה (כתובות, נתיבים) נשארים משמאל לימין.
- קובץ רישיון `.txt` צריך להיות שמור ב־UTF-8.
- כששם המוצר בעברית מומלץ לקבוע `install.folder` באנגלית, כי יש תוכנות שלא מסתדרות עם נתיב בעברית.

דוגמה: `examples/hebrew/installer.yaml`.

### הרצת פקודות בהתקנה ובהסרה

```yaml
actions:
  - name: configure
    when: install
    run: powershell.exe -NoProfile -ExecutionPolicy Bypass -File "[INSTALLFOLDER]scripts\configure.ps1" -ServerUrl "[SERVER_URL]"
    undo: cmd.exe /c del /q "[CommonAppDataFolder]My Co\My App\config.json"
  - name: cleanup
    when: uninstall
    run: cmd.exe /c del /q "[CommonAppDataFolder]My Co\My App\config.json"
    ignoreErrors: true
```

| `when` | מתי הפקודה רצה |
|---|---|
| `install` (ברירת מחדל) | אחרי העתקת הקבצים ולפני הפעלת השירותים. גם בשדרוג ובתיקון |
| `afterStart` | אחרי שהשירותים הופעלו |
| `uninstall` | בהסרה בלבד (לא בשדרוג), אחרי עצירת השירותים ולפני מחיקת הקבצים |

- הפקודה רצה בלי חלון, ובהרשאות מערכת בהתקנה לכל המחשב.
- הפלט שלה נכתב ל־`C:\ProgramData\<יצרן>\<מוצר>\install.log`.
- פקודה שנכשלת (קוד יציאה שאינו 0) מבטלת את ההתקנה, אלא אם הוגדר `ignoreErrors: true`.
- `undo` רצה אם ההתקנה נכשלת אחרי שהפקודה הסתיימה.
- אפשר להשתמש בערכי ההתקנה, למשל `[INSTALLFOLDER]` ושמות הפרמטרים. פקודה שמשתמשת בפרמטר סודי לא נכתבת ללוג.
- בשדרוג ובתיקון פרמטר סודי ריק, אלא אם הועבר שוב. סקריפט צריך לא לדרוס ערך קיים כשהוא מקבל ערך ריק.

הפקודות רצות דרך תוכנית עזר קטנה (`cmd/ib-run`) שמוטמעת ב־MSI. אחרי שינוי בה מריצים `scripts/build-helper.sh`.

## כללים חשובים

- `upgradeCode` מזהה את המוצר לאורך כל הגרסאות. **אסור לשנות אותו** אחרי ההפצה הראשונה.
- כדי ששדרוג יעבוד צריך להעלות את אחד משלושת המספרים הראשונים של `version`.

## מגבלות ידועות

- מסכי האשף בעברית ובאנגלית בלבד, עם התמונות המובנות של כלי הבנייה (אין עדיין לוגו מותאם).
- בהתקנה בעברית קובץ ה־MSI נשמר ב־UTF-8. במצב הזה Windows חותך טקסט באשף שבא אחרי פרמטר עם ערך בעברית, ולכן הכלי כותב את שם המוצר ישירות בטקסטים.
- אין עדיין `setup.exe` שמתקין רכיבים נדרשים (‎.NET, ‏VC++‎).
- אין עדיין חתימת קוד.
- הרצת פקודות דורשת Windows 64 ביט.

## בדיקות

```bash
go test ./...
```
