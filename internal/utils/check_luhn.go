package utils

func CheckLuhn(orderNumber string) bool {
	//	function checkLuhn(string purportedCC) {
	//	    int sum := 0
	//	    int nDigits := length(purportedCC)
	//	    int parity := nDigits modulus 2
	//	    for i from 0 to nDigits - 1 {
	//	        int digit := integer(purportedCC[i])
	//	        if i modulus 2 = parity
	//	            digit := digit × 2
	//	            if digit > 9
	//	                digit := digit - 9
	//	        sum := sum + digit
	//	    }
	//	    return (sum modulus 10) = 0
	//	}
	//
	//	function checkLuhn(ccn) {
	//	  const ccnS = ccn.toString();
	//	  let sum = 0;
	//	  const parity = (ccnS.length) % 2;
	//	  for (let i = 0; i < ccnS.length; i += 1) {
	//	    let digit = Number(ccnS[i]);
	//	    if (i % 2 === parity) {
	//	      digit *= 2;
	//	      if (digit > 9) {
	//	        digit -= 9;
	//	      }
	//	    }
	//	    sum += digit;
	//	  }
	//	  return Number(sum % 10) === 0;
	//	}
	return true
}
