package wxs

// hebrewText translates every fixed text of the wizard, both the dialogs
// defined here and those that come with the compiler.
var hebrewText = map[string]string{
	"[ProductName] Setup": "התקנת [ProductName]",

	// Buttons
	"Next": "הבא", "Back": "הקודם", "Cancel": "ביטול", "Finish": "סיום",
	"Yes": "כן", "No": "לא", "OK": "אישור", "Ignore": "התעלם", "Retry": "נסה שוב", "Exit": "יציאה",
	"Install": "התקן", "Update": "עדכן", "Change": "שנה", "Repair": "תקן", "Remove": "הסר",
	"Change...": "שינוי...", "Up": "למעלה", "New Folder": "תיקייה חדשה",

	// Welcome, resume and prepare
	"Welcome to the [ProductName] Setup Wizard": "ברוכים הבאים לאשף ההתקנה של [ProductName]",
	"The Setup Wizard will install [ProductName] on your computer. Click Next to continue or Cancel to exit the Setup Wizard.": "האשף יתקין את [ProductName] במחשב. לחצו על 'הבא' כדי להמשיך, או על 'ביטול' כדי לצאת.",
	"The Setup Wizard will update [ProductName] on your computer. Click Next to continue or Cancel to exit the Setup Wizard.":  "האשף יעדכן את [ProductName] במחשב. לחצו על 'הבא' כדי להמשיך, או על 'ביטול' כדי לצאת.",
	"Resuming the [ProductName] Setup Wizard": "המשך ההתקנה של [ProductName]",
	"The Setup Wizard will complete the installation of [ProductName] on your computer. Click Install to continue or Cancel to exit the Setup Wizard.": "האשף ישלים את ההתקנה של [ProductName] במחשב. לחצו על 'התקן' כדי להמשיך, או על 'ביטול' כדי לצאת.",
	"Please wait while the Setup Wizard prepares to guide you through the installation.":                                                               "נא להמתין, האשף מתכונן להתקנה.",

	// License, folder and settings
	"License Agreement": "הסכם רישיון",
	"Please read the following license agreement carefully.": "נא לקרוא את הסכם הרישיון.",
	"I accept the terms in the License Agreement":            "קראתי ואני מסכים לתנאי הסכם הרישיון",
	"Destination Folder": "תיקיית ההתקנה",
	"Click Next to install to this folder, or click Change to choose another.": "לחצו על 'הבא' כדי להתקין בתיקייה הזו, או על 'שינוי' כדי לבחור אחרת.",
	"Install [ProductName] to:":                    "התקנת [ProductName] בתיקייה:",
	"Change destination folder":                    "שינוי תיקיית ההתקנה",
	"Browse to the destination folder.":            "בחרו את תיקיית ההתקנה.",
	"Look in:":                                     "חיפוש ב:",
	"Folder name:":                                 "שם התיקייה:",
	"Settings":                                     "הגדרות",
	"Enter the settings for [ProductName].":        "הזינו את ההגדרות של [ProductName].",
	"Please fill in all the fields marked with *.": "יש למלא את כל השדות המסומנים ב-*.",

	// Ready
	"Ready to install [ProductName]": "מוכן להתקנת [ProductName]",
	"Ready to change [ProductName]":  "מוכן לשינוי [ProductName]",
	"Ready to repair [ProductName]":  "מוכן לתיקון [ProductName]",
	"Ready to remove [ProductName]":  "מוכן להסרת [ProductName]",
	"Ready to update [ProductName]":  "מוכן לעדכון [ProductName]",
	"Click Install to begin the installation. Click Back to review or change any of your installation settings. Click Cancel to exit the wizard.":                  "לחצו על 'התקן' כדי להתחיל בהתקנה, על 'הקודם' כדי לבדוק או לשנות את ההגדרות, או על 'ביטול' כדי לצאת.",
	"Click Change to begin the installation. Click Back to review or change any of your installation settings. Click Cancel to exit the wizard.":                   "לחצו על 'שנה' כדי להתחיל, על 'הקודם' כדי לבדוק או לשנות את ההגדרות, או על 'ביטול' כדי לצאת.",
	"Click Repair to repair the installation of [ProductName]. Click Back to review or change any of your installation settings. Click Cancel to exit the wizard.": "לחצו על 'תקן' כדי לתקן את ההתקנה של [ProductName], על 'הקודם' כדי לחזור, או על 'ביטול' כדי לצאת.",
	"Click Remove to remove [ProductName] from your computer. Click Back to review or change any of your installation settings. Click Cancel to exit the wizard.":  "לחצו על 'הסר' כדי להסיר את [ProductName] מהמחשב, על 'הקודם' כדי לחזור, או על 'ביטול' כדי לצאת.",
	"Click Update to update [ProductName] from your computer. Click Back to review or change any of your installation settings. Click Cancel to exit the wizard.":  "לחצו על 'עדכן' כדי לעדכן את [ProductName], על 'הקודם' כדי לחזור, או על 'ביטול' כדי לצאת.",

	// Progress
	"Installing [ProductName]":                                   "מתקין את [ProductName]",
	"Changing [ProductName]":                                     "משנה את [ProductName]",
	"Repairing [ProductName]":                                    "מתקן את [ProductName]",
	"Removing [ProductName]":                                     "מסיר את [ProductName]",
	"Updating [ProductName]":                                     "מעדכן את [ProductName]",
	"Please wait while the Setup Wizard installs [ProductName].": "נא להמתין בזמן ש-[ProductName] מותקן.",
	"Please wait while the Setup Wizard changes [ProductName].":  "נא להמתין בזמן השינוי של [ProductName].",
	"Please wait while the Setup Wizard repairs [ProductName].":  "נא להמתין בזמן התיקון של [ProductName].",
	"Please wait while the Setup Wizard removes [ProductName].":  "נא להמתין בזמן ההסרה של [ProductName].",
	"Please wait while the Setup Wizard updates [ProductName].":  "נא להמתין בזמן העדכון של [ProductName].",
	"Status:": "מצב:",

	// Finish, cancel and failure
	"Completed the [ProductName] Setup Wizard":                    "ההתקנה של [ProductName] הסתיימה",
	"Click the Finish button to exit the Setup Wizard.":           "לחצו על 'סיום' כדי לסגור את האשף.",
	"Are you sure you want to cancel [ProductName] installation?": "לבטל את ההתקנה של [ProductName]?",
	"[ProductName] Setup Wizard was interrupted":                  "ההתקנה של [ProductName] הופסקה",
	"[ProductName] setup was interrupted. Your system has not been modified. To install this program at a later time, please run the installation again. Click the Finish button to exit the Setup Wizard.": "ההתקנה של [ProductName] הופסקה, ולא נעשו שינויים במחשב. כדי להתקין במועד אחר, הפעילו שוב את ההתקנה. לחצו על 'סיום' כדי לסגור את האשף.",
	"[ProductName] Setup Wizard ended prematurely": "ההתקנה של [ProductName] נכשלה",
	"[ProductName] Setup Wizard ended prematurely because of an error. Your system has not been modified. To install this program at a later time, run Setup Wizard again. Click the Finish button to exit the Setup Wizard.": "ההתקנה של [ProductName] נעצרה בגלל שגיאה, ולא נעשו שינויים במחשב. כדי להתקין במועד אחר, הפעילו שוב את ההתקנה. לחצו על 'סיום' כדי לסגור את האשף.",
	"Information text": "מידע",

	// Repair and remove
	"Change, repair, or remove installation":    "שינוי, תיקון או הסרה",
	"Select the operation you wish to perform.": "בחרו את הפעולה הרצויה.",
	"The Setup Wizard allows you to change the way [ProductName] features are installed on your computer or to remove it from your computer. Click Next to continue or Cancel to exit the Setup Wizard.": "האשף מאפשר לתקן את ההתקנה של [ProductName] או להסיר אותה מהמחשב. לחצו על 'הבא' כדי להמשיך, או על 'ביטול' כדי לצאת.",
	"Lets you change the way features are installed.":                                                                      "שינוי הרכיבים המותקנים.",
	"Repairs errors in the most recent installation by fixing missing and corrupt files, shortcuts, and registry entries.": "תיקון קבצים, קיצורי דרך וערכי Registry חסרים או פגומים.",
	"Removes [ProductName] from your computer.":                                                                            "הסרת [ProductName] מהמחשב.",
	"[ProductName] has no independently selectable features.":                                                              "ל-[ProductName] אין רכיבים לבחירה.",
	"[ProductName] cannot be repaired.":                                                                                    "אי אפשר לתקן את [ProductName].",
	"[ProductName] cannot be removed.":                                                                                     "אי אפשר להסיר את [ProductName].",

	// Files in use
	"Files in Use": "קבצים בשימוש",
	"Some files that need to be updated are currently in use.": "חלק מהקבצים שצריך לעדכן נמצאים בשימוש.",
	"The following applications are using files that need to be updated by this setup. Close these applications and then click Retry to continue setup or Exit to exit it.":          "התוכנות הבאות משתמשות בקבצים שצריך לעדכן. סגרו אותן ולחצו על 'נסה שוב', או על 'יציאה' כדי לצאת.",
	"The following applications are using files that need to be updated by this setup. You can let Setup Wizard close them and attempt to restart them or reboot the machine later.": "התוכנות הבאות משתמשות בקבצים שצריך לעדכן. האשף יכול לסגור אותן ולנסות להפעיל אותן מחדש, או שתפעילו מחדש את המחשב אחר כך.",
	"Close the applications and attempt to restart them.":   "לסגור את התוכנות ולנסות להפעיל אותן מחדש",
	"Do not close applications. A reboot will be required.": "לא לסגור את התוכנות (תידרש הפעלה מחדש של המחשב)",

	// Units
	"bytes": "בתים",
}

// hebrewActions are the status lines of the progress page.
var hebrewActions = [][]string{
	{"CostInitialize", "מחשב את המקום הדרוש"},
	{"FileCost", "מחשב את המקום הדרוש"},
	{"CostFinalize", "מחשב את המקום הדרוש"},
	{"InstallValidate", "בודק את ההתקנה"},
	{"InstallInitialize", "מתחיל בהתקנה"},
	{"RemoveExistingProducts", "מסיר גרסה קודמת"},
	{"StopServices", "עוצר שירותים"},
	{"DeleteServices", "מסיר שירותים"},
	{"RemoveRegistryValues", "מסיר ערכי Registry"},
	{"RemoveShortcuts", "מסיר קיצורי דרך"},
	{"RemoveFiles", "מסיר קבצים"},
	{"InstallFiles", "מעתיק קבצים"},
	{"CreateShortcuts", "יוצר קיצורי דרך"},
	{"WriteRegistryValues", "כותב ערכי Registry"},
	{"InstallServices", "מתקין שירותים"},
	{"StartServices", "מפעיל שירותים"},
	{"RegisterProduct", "רושם את התוכנה"},
	{"PublishFeatures", "רושם את התוכנה"},
	{"PublishProduct", "רושם את התוכנה"},
	{"InstallFinalize", "מסיים"},
}
