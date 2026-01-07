# Currency Converter CLI

A terminal-based currency converter built with Go that provides real-time exchange rates through an interactive CLI interface.

## Features

- 💱 Real-time currency conversion using live exchange rates
- 🎨 Beautiful terminal UI with interactive forms
- 🌍 Support for multiple currencies (USD, JPY, RUB, INR)
- ⚡ Fast and lightweight CLI tool
- 🔒 Secure API key management via environment variables

## Demo
```
? Choose the base currency: ₹ Rupee (India)
? Choose the result currency: $ Dollar (USA)
? Enter base value: 1000

Base Value: 1000.00 INR
Rate (INR → USD): 0.012050
Converted Value: 12.05 USD
```

## Tech Stack

- **Go** - Core programming language
- **Charm Huh** - Terminal UI library for interactive forms
- **CurrencyAPI** - Real-time exchange rate data

## Prerequisites

- Go 1.16 or higher
- API key from [CurrencyAPI.com](https://currencyapi.com/)

## Installation

1. **Clone the repository**
```bash
git clone https://github.com/devnishanthub/currency-converter-cli.git
cd currency-converter-cli
```

2. **Install dependencies**
```bash
go mod init currency-converter
go get github.com/charmbracelet/huh
```

3. **Get your API key**
   - Sign up at [CurrencyAPI.com](https://currencyapi.com/)
   - Copy your API key from the dashboard

4. **Set up environment variable**

**Linux/Mac:**
```bash
export API_KEY_CURRENCY="your_api_key_here"
```

**Windows (PowerShell):**
```powershell
$env:API_KEY_CURRENCY="your_api_key_here"
```

**Permanent setup (Linux/Mac):**
```bash
echo 'export API_KEY_CURRENCY="your_api_key_here"' >> ~/.bashrc
source ~/.bashrc
```

5. **Run the application**
```bash
go run main.go
```

## Usage

1. Run the program: `go run main.go`
2. Select your base currency from the dropdown menu
3. Select your target currency from the dropdown menu
4. Enter the amount you want to convert
5. View the conversion result with exchange rate details

### Supported Currencies

- 🇺🇸 **USD** - US Dollar
- 🇯🇵 **JPY** - Japanese Yen
- 🇷🇺 **RUB** - Russian Ruble
- 🇮🇳 **INR** - Indian Rupee

## Building

To create a standalone executable:
```bash
go build -o currency-converter
```

Then run it:
```bash
./currency-converter
```

## Code Structure
```
.
├── main.go           # Main application file
└── README.md         # Project documentation
```

### Key Functions

- `main()` - Orchestrates the application flow
- `runForm()` - Creates interactive terminal form and collects user input
- `fetchRate()` - Makes API call to get real-time exchange rates

### Data Structures
```go
type ApiResponse struct {
    Data map[string]Currency `json:"data"`
}

type Currency struct {
    Code  string  `json:"code"`
    Value float64 `json:"value"`
}

type FormData struct {
    Base         string
    Result       string
    BaseValueStr string
    BaseValue    float64
}
```

## API Integration

This project uses the [CurrencyAPI](https://currencyapi.com/) for fetching real-time exchange rates.

**Endpoint:**
```
GET https://api.currencyapi.com/v3/latest
```

**Parameters:**
- `base_currency` - The currency to convert from
- `currencies` - The currency to convert to

## Error Handling

The application handles various error scenarios:
- Missing API key
- Invalid numeric input
- Network errors
- API request failures
- JSON parsing errors

## Limitations & Future Improvements

### Current Limitations
- Limited to 4 predefined currencies
- Requires internet connection
- No offline caching
- No historical exchange rate data
- No batch conversions

### Potential Enhancements
- [ ] Add more currencies (EUR, GBP, CAD, AUD, etc.)
- [ ] Implement rate caching to reduce API calls
- [ ] Add historical exchange rate queries
- [ ] Support batch conversions
- [ ] Add reverse conversion display
- [ ] Implement conversion history
- [ ] Add support for cryptocurrency conversions
- [ ] Create a config file for favorite currencies
- [ ] Add unit tests
- [ ] Implement rate limiting
- [ ] Add offline mode with last known rates
- [ ] Create a web UI version

## Testing

Manual testing steps:

1. **Valid conversion:**
```bash
go run main.go
# Select: INR → USD, Amount: 1000
# Expected: Displays conversion with rate
```

2. **Invalid input:**
```bash
go run main.go
# Enter non-numeric value
# Expected: Shows validation error
```

3. **Missing API key:**
```bash
unset API_KEY_CURRENCY
go run main.go
# Expected: Error message about missing API key
```

## Troubleshooting

**"API_KEY_CURRENCY not set" error:**
- Ensure you've set the environment variable correctly
- Check spelling and case sensitivity
- Try restarting your terminal after setting the variable

**Network errors:**
- Check your internet connection
- Verify the API endpoint is accessible
- Ensure your API key is valid and not expired

**Invalid float value:**
- Enter only numeric values
- Use decimal point (.) for fractional amounts
- Don't include currency symbols or commas

## Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `API_KEY_CURRENCY` | Your CurrencyAPI.com API key | Yes |

## Dependencies
```go
require (
    github.com/charmbracelet/huh v0.x.x
)
```

## Learning Outcomes

Building this project taught me:
- Creating interactive CLI applications with Charm libraries
- Working with external APIs in Go
- JSON unmarshaling and struct mapping
- Environment variable management
- Form validation in terminal interfaces
- HTTP request handling with custom headers
- Error handling and graceful degradation
- String to float conversion and validation

## Contributing

Contributions are welcome! Feel free to:
- Report bugs
- Suggest new features
- Add more currencies
- Improve error handling
- Submit pull requests

## License

This project is open source and available under the MIT License.

## Connect

- GitHub: [devnishanthub](https://github.com/devnishanthub)
- Blog: [nishant21.hashnode.dev](https://nishant21.hashnode.dev)
- X: [@lumenx21](https://x.com/lumenx21)
- LinkedIn: [nishantkumar-devops](https://www.linkedin.com/in/nishantkumar-devops/)

## Acknowledgments

- [Charm](https://charm.sh/) for the beautiful terminal UI library
- [CurrencyAPI](https://currencyapi.com/) for providing reliable exchange rate data
- The Go community for excellent documentation

## Related Projects

Check out my other Go projects:
- [Web Crawler](https://github.com/devnishanthub/web-crawler-go)
- [URL Shortener](https://github.com/devnishanthub/url-shortener-go)

---

Built with ❤️ while exploring Go's CLI capabilities
