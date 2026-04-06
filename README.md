# timeat

CLI tool to display the current time for any city or UTC in both 24-hour and 12-hour formats.

## Installation

```bash
go install .
```

## Usage

```bash
timeat utc
timeat "New York"
timeat Los Angeles
timeat washington dc
```

### Example Output

```
$ timeat Los Angeles
Location: Los Angeles, California, United States
12-hour:  07:30:45 AM
24-hour:  07:30:45
```
